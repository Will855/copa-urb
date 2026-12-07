package captain

import (
	"context"
	"errors"
	"fmt"
	"strings"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/roster"
	"github.com/copaurb/futsalpro/backend/internal/platform/clock"
	"github.com/copaurb/futsalpro/backend/internal/platform/idgen"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
	"github.com/copaurb/futsalpro/backend/internal/shared/ports"
)

// captainPINLength es la longitud exacta del PIN del capitan.
const captainPINLength = 6

// Service orquesta el flujo del capitan sobre las plantillas.
type Service struct {
	repo   Repository
	rules  TournamentRulesProvider
	tokens CaptainTokenIssuer
	hasher ports.PasswordHasher
	txm    ports.TxManager
	ids    idgen.Generator
	clock  clock.Clock
}

// NewService construye el servicio de capitan.
func NewService(
	repo Repository,
	rules TournamentRulesProvider,
	tokens CaptainTokenIssuer,
	hasher ports.PasswordHasher,
	txm ports.TxManager,
	ids idgen.Generator,
	clk clock.Clock,
) *Service {
	return &Service{repo: repo, rules: rules, tokens: tokens, hasher: hasher, txm: txm, ids: ids, clock: clk}
}

// ValidCaptainPIN exige un PIN de 6 digitos numericos.
func ValidCaptainPIN(pin string) error {
	if len(pin) != captainPINLength {
		return contract.Validation("el PIN del capitan debe tener 6 digitos", map[string]any{
			"pin": pin,
		})
	}
	for _, r := range pin {
		if r < '0' || r > '9' {
			return contract.Validation("el PIN del capitan debe tener 6 digitos numericos", map[string]any{
				"pin": pin,
			})
		}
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
