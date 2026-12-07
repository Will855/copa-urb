package roster

import "regexp"

// invitationTokenPattern valida el formato INV-<SLUG>-<RAND>.
// El sufijo son 8 caracteres hexadecimales en mayuscula y el slug puede
// contener guiones (ver idgen.InvitationToken).
var invitationTokenPattern = regexp.MustCompile(`^INV-[A-Z0-9-]{1,20}-[A-F0-9]{8}$`)

// ValidInvitationToken comprueba el formato del token de invitacion.
// Devuelve un AppError de validacion si no cumple el formato.
func ValidInvitationToken(token string) error {
	if !invitationTokenPattern.MatchString(token) {
		return ErrInvalidToken(token)
	}
	return nil
}

// IsInvitationToken formato-lite para uso interno sin error.
func IsInvitationToken(token string) bool {
	return invitationTokenPattern.MatchString(token)
}

// CanBeRedeemed indica si la invitacion puede pasar a REDEEMED.
func (i Invitation) CanBeRedeemed() bool {
	return i.Status == InvitationAvailable
}

// CanBeRevoked indica si la invitacion puede pasar a REVOKED.
// Una invitacion ya canjeada no se revoca: el equipo ya existe.
func (i Invitation) CanBeRevoked() bool {
	return i.Status == InvitationAvailable
}

// Redeem devuelve una copia de la invitacion en estado REDEEMED.
func (i Invitation) Redeem() (Invitation, error) {
	switch i.Status {
	case InvitationAvailable:
		i.Status = InvitationRedeemed
		return i, nil
	case InvitationRedeemed:
		return i, ErrTokenRedeemed()
	default:
		return i, ErrTokenRevoked()
	}
}

// Revoke devuelve una copia de la invitacion en estado REVOKED.
func (i Invitation) Revoke() (Invitation, error) {
	if !i.CanBeRevoked() {
		if i.Status == InvitationRedeemed {
			return i, ErrTokenRedeemed()
		}
		return i, ErrTokenRevoked()
	}
	i.Status = InvitationRevoked
	return i, nil
}
