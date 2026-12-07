package news

import (
	"strings"
	"unicode"

	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// Limites del slug: el indice unico global de news_posts es UNIQUE sobre
// slug, por lo que el slug no puede depender del torneo.
const (
	SlugMinLength = 3
	SlugMaxLength = 120
)

// accentFolds sustituye los caracteres acentuados del castellano por su
// equivalente ASCII. Se hace de forma explicita (y no con unicode.NFD)
// para no depender de x/text y mantener el dominio sin dependencias
// externas.
var accentFolds = strings.NewReplacer(
	"á", "a", "à", "a", "ä", "a", "â", "a", "ã", "a",
	"é", "e", "è", "e", "ë", "e", "ê", "e",
	"í", "i", "ì", "i", "ï", "i", "î", "i",
	"ó", "o", "ò", "o", "ö", "o", "ô", "o", "õ", "o",
	"ú", "u", "ù", "u", "ü", "u", "û", "u",
	"ñ", "n", "ç", "c", "ý", "y",
)

// NormalizeSlug convierte un texto libre en un slug utilizable en URLs.
//
// Reglas: minusculas, sin acentos ni diacriticos, separador unico '-',
// sin guiones al inicio ni al final. Es idempotente: normalizar un slug ya
// normalizado devuelve el mismo valor.
func NormalizeSlug(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = accentFolds.Replace(s)

	var b strings.Builder
	b.Grow(len(s))

	for _, r := range s {
		switch {
		case r == '-' || r == '_' || unicode.IsSpace(r):
			b.WriteRune('-')
		case isSlugRune(r):
			b.WriteRune(r)
		default:
			// Cualquier otro simbolo (puntuacion, emojis) se descarta
			// como separador.
			b.WriteRune('-')
		}
	}

	out := b.String()
	for strings.Contains(out, "--") {
		out = strings.ReplaceAll(out, "--", "-")
	}
	return strings.Trim(out, "-")
}

// isSlugRune indica si el rune es alfanumerico ASCII valido para un slug.
func isSlugRune(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
}

// ValidateSlug comprueba que un slug normalizado sea utilizable.
//
// Devuelve un *contract.AppError de tipo VALIDATION_ERROR para que el
// adaptador HTTP lo traduzca sin conocer reglas de dominio.
func ValidateSlug(slug string) *contract.AppError {
	if slug == "" {
		return contract.Validation("el slug es obligatorio", map[string]any{"field": "slug"})
	}
	if len(slug) < SlugMinLength {
		return contract.Validation("el slug es demasiado corto", map[string]any{
			"field": "slug",
			"min":   SlugMinLength,
		})
	}
	if len(slug) > SlugMaxLength {
		return contract.Validation("el slug es demasiado largo", map[string]any{
			"field": "slug",
			"max":   SlugMaxLength,
		})
	}
	if strings.HasPrefix(slug, "-") || strings.HasSuffix(slug, "-") {
		return contract.Validation("el slug no puede empezar ni terminar con '-'", map[string]any{
			"field": "slug",
		})
	}
	if strings.Contains(slug, "--") {
		return contract.Validation("el slug no puede contener guiones consecutivos", map[string]any{
			"field": "slug",
		})
	}
	for _, r := range slug {
		if !isSlugRune(r) && r != '-' {
			return contract.Validation("el slug solo admite letras, digitos y guiones", map[string]any{
				"field": "slug",
			})
		}
	}
	return nil
}
