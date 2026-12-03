package news

import "github.com/copaurb/futsalpro/backend/internal/shared/contract"

// ErrInvalidCategory builds the validation error for an unknown category.
func ErrInvalidCategory(value string) *contract.AppError {
	return contract.Validation("categoria de noticia invalida", map[string]any{
		"field":    "category",
		"value":    value,
		"allowed":  categoryNames(),
	})
}

// ErrEmptyTitle builds the validation error for an empty title.
func ErrEmptyTitle() *contract.AppError {
	return contract.Validation("el titulo es obligatorio", map[string]any{"field": "title"})
}

// ErrEmptySummary builds the validation error for an empty summary.
func ErrEmptySummary() *contract.AppError {
	return contract.Validation("el resumen es obligatorio", map[string]any{"field": "summary"})
}

// ErrEmptyBody builds the validation error for an empty body.
func ErrEmptyBody() *contract.AppError {
	return contract.Validation("el cuerpo de la noticia es obligatorio", map[string]any{
		"field": "bodyMd",
	})
}

// ErrSlugTaken builds the conflict error for a duplicated slug.
func ErrSlugTaken(slug string) *contract.AppError {
	return contract.Conflict("ya existe una noticia con ese slug").WithDetails(map[string]any{
		"field": "slug",
		"slug":  slug,
	})
}

// categoryNames lists the valid category names for error details.
func categoryNames() []string {
	out := make([]string, 0, 4)
	for _, c := range AllCategories() {
		out = append(out, string(c))
	}
	return out
}
