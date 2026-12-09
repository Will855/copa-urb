package main

import (
	"strings"
	"testing"
)

// defaultTestPINLength es la longitud de PIN por defecto (6 digitos).
const defaultTestPINLength = 6

// setEnv define una variable de entorno para el test y la restaura al final.
func setEnv(t *testing.T, key, value string) {
	t.Helper()
	t.Setenv(key, value)
}

func TestLoadSeedCredentialsDesarrolloUsaPorDefecto(t *testing.T) {
	t.Setenv("ADMIN_EMAIL", "")
	t.Setenv("ADMIN_PASSWORD", "")
	t.Setenv("SEED_CAPTAIN_PIN", "")

	c, err := loadSeedCredentials("development", defaultTestPINLength)
	if err != nil {
		t.Fatalf("no esperaba error en desarrollo: %v", err)
	}
	if c.AdminEmail != devAdminEmail || c.AdminPassword != devAdminPassword || c.CaptainPIN != devCaptainPIN {
		t.Fatalf("credenciales de desarrollo inesperadas: %+v", c)
	}
	if !c.Development {
		t.Fatal("Development deberia ser true")
	}
}

func TestLoadSeedCredentialsProduccionExigeAdminPassword(t *testing.T) {
	t.Setenv("ADMIN_PASSWORD", "")
	t.Setenv("SEED_CAPTAIN_PIN", "482913")

	_, err := loadSeedCredentials("production", defaultTestPINLength)
	if err == nil {
		t.Fatal("esperaba error sin ADMIN_PASSWORD en produccion")
	}
	if !strings.Contains(err.Error(), "ADMIN_PASSWORD es obligatorio fuera de desarrollo") {
		t.Fatalf("mensaje inesperado: %v", err)
	}
}

func TestLoadSeedCredentialsProduccionRechazaPasswordDeDesarrollo(t *testing.T) {
	t.Setenv("ADMIN_PASSWORD", devAdminPassword)
	t.Setenv("SEED_CAPTAIN_PIN", "482913")

	if _, err := loadSeedCredentials("production", defaultTestPINLength); err == nil {
		t.Fatal("esperaba error con la password de desarrollo en produccion")
	}
}

func TestLoadSeedCredentialsProduccionExigeCaptainPIN(t *testing.T) {
	t.Setenv("ADMIN_PASSWORD", "una-password-larga-y-aleatoria")
	t.Setenv("SEED_CAPTAIN_PIN", "")

	_, err := loadSeedCredentials("production", defaultTestPINLength)
	if err == nil || !strings.Contains(err.Error(), "SEED_CAPTAIN_PIN") {
		t.Fatalf("esperaba error de SEED_CAPTAIN_PIN, obtuve: %v", err)
	}

	t.Setenv("SEED_CAPTAIN_PIN", devCaptainPIN)
	if _, err := loadSeedCredentials("production", defaultTestPINLength); err == nil {
		t.Fatal("esperaba error con el PIN de desarrollo en produccion")
	}

	t.Setenv("SEED_CAPTAIN_PIN", "12a456")
	if _, err := loadSeedCredentials("production", defaultTestPINLength); err == nil {
		t.Fatal("esperaba error con un PIN que no son 6 digitos")
	}
}

func TestLoadSeedCredentialsProduccionLeeEntorno(t *testing.T) {
	setEnv(t, "ADMIN_EMAIL", "admin@ejemplo.com")
	setEnv(t, "ADMIN_PASSWORD", "una-password-larga-y-aleatoria")
	setEnv(t, "SEED_CAPTAIN_PIN", "482913")

	c, err := loadSeedCredentials("production", defaultTestPINLength)
	if err != nil {
		t.Fatalf("no esperaba error: %v", err)
	}
	if c.AdminEmail != "admin@ejemplo.com" || c.AdminPassword != "una-password-larga-y-aleatoria" || c.CaptainPIN != "482913" {
		t.Fatalf("credenciales inesperadas: %+v", c)
	}
	if c.Development {
		t.Fatal("Development deberia ser false")
	}
}

func TestLoadSeedCredentialsEmailInvalido(t *testing.T) {
	setEnv(t, "ADMIN_EMAIL", "no-es-un-correo")

	if _, err := loadSeedCredentials("development", defaultTestPINLength); err == nil {
		t.Fatal("esperaba error con un ADMIN_EMAIL invalido")
	}
}

func TestLoadSeedCredentialsRechazaMarcadorDeEjemplo(t *testing.T) {
	setEnv(t, "ADMIN_EMAIL", "admin@ejemplo.com")
	setEnv(t, "ADMIN_PASSWORD", "<<CAMBIAR: contrasena larga y aleatoria>>")
	setEnv(t, "SEED_CAPTAIN_PIN", "482913")

	_, err := loadSeedCredentials("production", defaultTestPINLength)
	if err == nil || !strings.Contains(err.Error(), "ADMIN_PASSWORD") {
		t.Fatalf("esperaba error por el marcador de .env.example, obtuve: %v", err)
	}
}

// TestLoadSeedCredentialsConPINDe8Digitos comprueba que, con
// CAPTAIN_PIN_LENGTH=8, el seed acepta un SEED_CAPTAIN_PIN de 8 digitos.
func TestLoadSeedCredentialsConPINDe8Digitos(t *testing.T) {
	setEnv(t, "ADMIN_EMAIL", "admin@ejemplo.com")
	setEnv(t, "ADMIN_PASSWORD", "una-password-larga-y-aleatoria")
	setEnv(t, "SEED_CAPTAIN_PIN", "87654321")

	c, err := loadSeedCredentials("production", 8)
	if err != nil {
		t.Fatalf("no esperaba error: %v", err)
	}
	if c.CaptainPIN != "87654321" {
		t.Fatalf("PIN inesperado: %+v", c)
	}
}

// TestLoadSeedCredentialsRechazaPINDe6DigitosConLongitud8 comprueba que, con
// CAPTAIN_PIN_LENGTH=8, un PIN de 6 digitos se rechaza y el mensaje dice la
// longitud real (8), no 6.
func TestLoadSeedCredentialsRechazaPINDe6DigitosConLongitud8(t *testing.T) {
	setEnv(t, "ADMIN_EMAIL", "admin@ejemplo.com")
	setEnv(t, "ADMIN_PASSWORD", "una-password-larga-y-aleatoria")
	setEnv(t, "SEED_CAPTAIN_PIN", "123456")

	_, err := loadSeedCredentials("production", 8)
	if err == nil {
		t.Fatal("esperaba error con un PIN de 6 digitos y longitud 8")
	}
	if !strings.Contains(err.Error(), "8 digitos") {
		t.Fatalf("el mensaje deberia decir la longitud real, obtuve: %v", err)
	}
	if strings.Contains(err.Error(), "6 digitos") {
		t.Fatalf("el mensaje no debe mentir sobre la longitud, obtuve: %v", err)
	}
}

// TestLoadSeedCredentialsProduccionExigeCaptainPINDe8Digitos comprueba que
// el mensaje de "SEED_CAPTAIN_PIN es obligatorio" dice la longitud
// configurada.
func TestLoadSeedCredentialsProduccionExigeCaptainPINDe8Digitos(t *testing.T) {
	setEnv(t, "ADMIN_PASSWORD", "una-password-larga-y-aleatoria")
	setEnv(t, "SEED_CAPTAIN_PIN", "")

	_, err := loadSeedCredentials("production", 8)
	if err == nil {
		t.Fatal("esperaba error sin SEED_CAPTAIN_PIN en produccion")
	}
	if !strings.Contains(err.Error(), "8 digitos") {
		t.Fatalf("el mensaje deberia decir la longitud real, obtuve: %v", err)
	}
}

// TestLoadSeedCredentialsDesarrolloConPINDe8Digitos comprueba que en
// desarrollo el PIN por defecto se deriva de la longitud configurada.
func TestLoadSeedCredentialsDesarrolloConPINDe8Digitos(t *testing.T) {
	t.Setenv("ADMIN_EMAIL", "")
	t.Setenv("ADMIN_PASSWORD", "")
	t.Setenv("SEED_CAPTAIN_PIN", "")

	c, err := loadSeedCredentials("development", 8)
	if err != nil {
		t.Fatalf("no esperaba error en desarrollo: %v", err)
	}
	if len(c.CaptainPIN) != 8 {
		t.Fatalf("el PIN de desarrollo deberia tener 8 digitos: %q", c.CaptainPIN)
	}
	if c.CaptainPIN == devCaptainPIN {
		t.Fatal("el PIN de desarrollo no puede ser el de 6 digitos con longitud 8")
	}
}
