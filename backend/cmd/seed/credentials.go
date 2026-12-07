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
//	SEED_CAPTAIN_PIN PIN de 6 digitos de los equipos de demostracion.
//	                 Fuera de desarrollo es OBLIGATORIO y no puede ser el de
//	                 desarrollo. En desarrollo, por defecto devCaptainPIN.
//
// Se llama antes de tocar la base de datos: si falta algo, el seed falla sin
// haber creado nada.
func loadSeedCredentials(appEnv string) (seedCredentials, error) {
	dev := isDevelopment(appEnv)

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
				"SEED_CAPTAIN_PIN es obligatorio fuera de desarrollo (APP_ENV=%s): 6 digitos, distinto de %s", appEnv, devCaptainPIN)
		}
		c.CaptainPIN = devCaptainPIN
	} else if !dev && c.CaptainPIN == devCaptainPIN {
		return seedCredentials{}, fmt.Errorf(
			"SEED_CAPTAIN_PIN no puede ser el PIN de desarrollo (%s) fuera de desarrollo (APP_ENV=%s): esta en el repositorio", devCaptainPIN, appEnv)
	}
	if err := domainauth.ValidatePIN(c.CaptainPIN); err != nil {
		return seedCredentials{}, fmt.Errorf("SEED_CAPTAIN_PIN debe ser de 6 digitos numericos")
	}

	return c, nil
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
