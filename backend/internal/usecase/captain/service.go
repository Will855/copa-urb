package captain

import (
	"context"
	"errors"
	"fmt"
	"strings"

	domainauth "github.com/copaurb/futsalpro/backend/internal/domain/auth"
	domain "github.com/copaurb/futsalpro/backend/internal/domain/roster"
	"github.com/copaurb/futsalpro/backend/internal/platform/clock"
	"github.com/copaurb/futsalpro/backend/internal/platform/idgen"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	"github.com/copaurb/futsalpro/backend/internal/shared/ports"
)

// Service orquesta el flujo del capitan sobre las plantillas.
type Service struct {
	repo   Repository
	rules  TournamentRulesProvider
	tokens CaptainTokenIssuer
	hasher ports.PasswordHasher
	txm    ports.TxManager
	ids    idgen.Generator
	clock  clock.Clock
	// pinLength es la longitud exacta que debe tener el PIN del capitan
	// (CAPTAIN_PIN_LENGTH, 6 por defecto).
	pinLength int
}

// NewService construye el servicio de capitan.
//
// pinLength es la longitud exigida al PIN del capitan: la fija la
// configuracion para que el PIN no tenga una regla distinta en cada capa.
func NewService(
	repo Repository,
	rules TournamentRulesProvider,
	tokens CaptainTokenIssuer,
	hasher ports.PasswordHasher,
	txm ports.TxManager,
	ids idgen.Generator,
	clk clock.Clock,
	pinLength int,
) *Service {
	return &Service{
		repo:      repo,
		rules:     rules,
		tokens:    tokens,
		hasher:    hasher,
		txm:       txm,
		ids:       ids,
		clock:     clk,
		pinLength: pinLength,
	}
}

// ValidCaptainPIN exige un PIN numerico de la longitud configurada.
//
// La regla vive en el dominio (domain/auth): aqui se delega para no
// mantener dos definiciones que puedan divergir.
func ValidCaptainPIN(pin string, length int) error {
	if err := domainauth.ValidatePIN(pin, length); err != nil {
		return err
	}
	return nil
}

// checkDeadline valida que la plantilla siga editable.
//
// El plazo se lee siempre de la configuracion del torneo (nunca se quema).
func (s *Service) checkDeadline(ctx context.Context, tournamentID string) error {
	rules, err := s.rules.GetRules(ctx, tournamentID)
	if err != nil {
		return err
	}
	if s.clock.NowUTC().After(rules.RegistrationDeadlineUTC) {
		return domain.ErrRegistrationClosed()
	}
	return nil
}

// teamRules devuelve las reglas del torneo de un equipo.
func (s *Service) teamRules(ctx context.Context, tournamentID string) (Rules, error) {
	rules, err := s.rules.GetRules(ctx, tournamentID)
	if err != nil {
		return Rules{}, fmt.Errorf("captain: no se pudieron leer las reglas del torneo: %w", err)
	}
	return rules, nil
}

// normalizeTrim recorta espacios sobrantes de un texto de entrada.
func normalizeTrim(s string) string {
	return strings.TrimSpace(s)
}

// notFound traduce el sentinel de dominio a un 404 de la API.
func notFound(err error, message string) error {
	if errors.Is(err, domain.ErrNotFound) {
		return contract.NotFound(message)
	}
	return err
}
