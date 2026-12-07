// Package roster expone la administracion de invitaciones del modulo roster.
//
// Es un adaptador delgado: traduce HTTP <-> caso de uso, sin reglas de
// negocio. Los endpoints exigen rol ADMIN.
package roster

import (
	"time"

	domain "github.com/copaurb/futsalpro/backend/internal/domain/roster"
)

// GenerateInvitationRequest es el cuerpo de
// POST /api/v1/admin/tournaments/:id/invitations.
type GenerateInvitationRequest struct {
	// Urbanization es la urbanizacion a la que se le concede el token.
	Urbanization string `json:"urbanization"`
}

// InvitationResponse es la representacion JSON de un token de invitacion.
//
// El token se expone tal cual: es el dato que el administrador entrega al
// capitan de la urbanizacion para canjearlo.
type InvitationResponse struct {
	ID            string  `json:"id"`
	Token         string  `json:"token"`
	Urbanization  string  `json:"urbanization"`
	Status        string  `json:"status"`
	RedeemedAtUtc *string `json:"redeemedAtUtc,omitempty"`
	CreatedAtUtc  string  `json:"createdAtUtc"`
}

// ListInvitationsResponse es el cuerpo de
// GET /api/v1/admin/tournaments/:id/invitations.
type ListInvitationsResponse struct {
	Items []InvitationResponse `json:"items"`
	Total int                  `json:"total"`
}

// toResponse mapea la entidad de dominio a su DTO.
func toResponse(inv domain.Invitation) InvitationResponse {
	return InvitationResponse{
		ID:            inv.ID,
		Token:         inv.Token,
		Urbanization:  inv.Urbanization,
		Status:        string(inv.Status),
		RedeemedAtUtc: formatOptionalTime(inv.RedeemedAtUTC),
		CreatedAtUtc:  formatTime(inv.CreatedAtUTC),
	}
}

// toResponseList mapea una lista de invitaciones a su DTO.
//
// Devuelve un slice vacio (nunca nil) para que el JSON sea `[]` y no `null`.
func toResponseList(items []domain.Invitation) []InvitationResponse {
	out := make([]InvitationResponse, 0, len(items))
	for _, inv := range items {
		out = append(out, toResponse(inv))
	}
	return out
}

// formatTime serializa un instante en RFC 3339 UTC.
func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

// formatOptionalTime serializa un instante opcional en RFC 3339 UTC.
func formatOptionalTime(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := formatTime(*t)
	return &s
}
