package main

import (
	"fmt"
	"os"
	"strings"

	domainauth "github.com/copaurb/futsalpro/backend/internal/domain/auth"
)

// seedCredentials son las credenciales con las que el seed crea (o
// sincroniza) el admin y los equipos de demostracion. Nunca se imprimen.
type seedCredentials struct {
	AdminEmail    string
	AdminPassword string
	CaptainPIN    string
	// Development indica si el seed corre en desarrollo local.
	Development bool
}

// isDevelopment indica si el entorno es el de desarrollo local, el unico en
// el que se aceptan las credenciales por defecto.
func isDevelopment(appEnv string) bool {
	return strings.EqualFold(strings.TrimSpace(appEnv), "development")
}

// loadSeedCredentials lee las credenciales del entorno y las valida.
//
//	ADMIN_EMAIL      correo del admin. No es un secreto: por defecto,
//	                 devAdminEmail.
//	ADMIN_PASSWORD   contrasena del admin. Fuera de desarrollo es OBLIGATORIA
//	                 y no puede ser la de desarrollo (esta en el repositorio).
//	                 En desarrollo, por defecto devAdminPassword.
//	SEED_CAPTAIN_PIN PIN de los equipos de demostracion, con la longitud
//	                 configurada (CAPTAIN_PIN_LENGTH, 6 digitos por defecto).
//	                 Fuera de desarrollo es OBLIGATORIO y no puede ser el de
//	                 desarrollo. En desarrollo, por defecto el PIN de
//	                 desarrollo de esa longitud (devCaptainPINFor).
//
// pinLength es la longitud exigida al PIN: la pasa la configuracion para que
// el seed valide el PIN con la misma regla que la API.
//
// Se llama antes de tocar la base de datos: si falta algo, el seed falla sin
// haber creado nada.
func loadSeedCredentials(appEnv string, pinLength int) (seedCredentials, error) {
	dev := isDevelopment(appEnv)
	// El PIN de desarrollo se deriva de la longitud configurada para que el
	// seed de desarrollo siga funcionando con CAPTAIN_PIN_LENGTH != 6.
	devPIN := devCaptainPINFor(pinLength)

	c := seedCredentials{
		AdminEmail:    envOr("ADMIN_EMAIL", devAdminEmail),
		AdminPassword: envOr("ADMIN_PASSWORD", ""),
		CaptainPIN:    envOr("SEED_CAPTAIN_PIN", ""),
		Development:   dev,
	}

	if err := domainauth.ValidateEmail(c.AdminEmail); err != nil {
		return seedCredentials{}, fmt.Errorf("ADMIN_EMAIL no es un correo valido: %q", c.AdminEmail)
	}
	if err := rejectPlaceholder("ADMIN_EMAIL", c.AdminEmail, appEnv); err != nil {
		return seedCredentials{}, err
	}
	if err := rejectPlaceholder("ADMIN_PASSWORD", c.AdminPassword, appEnv); err != nil {
		return seedCredentials{}, err
	}
	if err := rejectPlaceholder("SEED_CAPTAIN_PIN", c.CaptainPIN, appEnv); err != nil {
		return seedCredentials{}, err
	}

	if c.AdminPassword == "" {
		if !dev {
			return seedCredentials{}, fmt.Errorf(
				"ADMIN_PASSWORD es obligatorio fuera de desarrollo (APP_ENV=%s): el seed no crea un admin con la contrasena de por defecto", appEnv)
		}
		c.AdminPassword = devAdminPassword
	} else if !dev && c.AdminPassword == devAdminPassword {
		return seedCredentials{}, fmt.Errorf(
			"ADMIN_PASSWORD no puede ser la contrasena de desarrollo fuera de desarrollo (APP_ENV=%s): esta en el repositorio", appEnv)
	}

	if c.CaptainPIN == "" {
		if !dev {
			return seedCredentials{}, fmt.Errorf(
				"SEED_CAPTAIN_PIN es obligatorio fuera de desarrollo (APP_ENV=%s): %d digitos, distinto de %s",
				appEnv, pinLength, devPIN)
		}
		c.CaptainPIN = devPIN
	} else if !dev && c.CaptainPIN == devPIN {
		return seedCredentials{}, fmt.Errorf(
			"SEED_CAPTAIN_PIN no puede ser el PIN de desarrollo (%s) fuera de desarrollo (APP_ENV=%s): esta en el repositorio", devPIN, appEnv)
	}
	if err := domainauth.ValidatePIN(c.CaptainPIN, pinLength); err != nil {
		return seedCredentials{}, fmt.Errorf(
			"SEED_CAPTAIN_PIN debe ser de %d digitos numericos", pinLength)
	}

	return c, nil
}

// devCaptainPINFor devuelve el PIN de desarrollo para la longitud dada.
//
// El PIN de desarrollo son 6 digitos ("123456"); con una longitud mayor se
// completa con ceros para que el PIN por defecto siga siendo valido (y
// siga siendo solo de desarrollo).
func devCaptainPINFor(length int) string {
	if length <= len(devCaptainPIN) {
		return devCaptainPIN[:length]
	}
	return devCaptainPIN + strings.Repeat("0", length-len(devCaptainPIN))
}

// placeholderMarker es el marcador que usa .env.example en los valores que hay
// que sustituir (<<CAMBIAR: ...>>). Si llega tal cual, el .env se ha copiado
// sin rellenar y el despliegue no esta configurado.
const placeholderMarker = "<<"

// rejectPlaceholder falla si el valor conserva el marcador de .env.example:
// una contrasena de ejemplo que "funciona" es una contrasena publica.
func rejectPlaceholder(name, value, appEnv string) error {
	if strings.Contains(value, placeholderMarker) {
		return fmt.Errorf(
			"%s conserva el marcador %q de .env.example: sustituyelo por un valor real (APP_ENV=%s)", name, placeholderMarker, appEnv)
	}
	return nil
}

// envOr devuelve el valor de la variable de entorno o, si no esta definida o
// solo contiene espacios, el valor por defecto. No recorta el valor: una
// contrasena con espacios se respeta tal cual.
func envOr(key, def string) string {
	v, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(v) == "" {
		return def
	}
	return v
}
