package news

// Category clasifica editorialmente un comunicado.
//
// Las categorias son un conjunto cerrado: el dominio nunca acepta un valor
// fuera de esta lista para evitar que el frontend tenga que conocer
// variantes no previstas.
type Category string

const (
	// CategoryAviso son avisos generales de la plataforma (mantenimiento,
	// cambios de calendario, recordatorios).
	CategoryAviso Category = "AVISO"
	// CategoryTorneo comunica la vida de un torneo concreto: inscripciones,
	// fases, reglas especiales.
	CategoryTorneo Category = "TORNEO"
	// CategoryResultado resume lo ocurrido en partidos o jornadas.
	CategoryResultado Category = "RESULTADO"
	// CategoryDisciplina comunica sanciones, faltas y decisiones del
	// comite de disciplina.
	CategoryDisciplina Category = "DISCIPLINA"
)

// AllCategories devuelve el catalogo completo en orden de presentacion.
func AllCategories() []Category {
	return []Category{
		CategoryAviso,
		CategoryTorneo,
		CategoryResultado,
		CategoryDisciplina,
	}
}

// Valid indica si la categoria pertenece al catalogo.
func (c Category) Valid() bool {
	switch c {
	case CategoryAviso, CategoryTorneo, CategoryResultado, CategoryDisciplina:
		return true
	}
	return false
}

// String devuelve el valor persistido de la categoria.
func (c Category) String() string { return string(c) }

// ParseCategory convierte un texto en categoria; ok es false si no es valida.
func ParseCategory(s string) (Category, bool) {
	c := Category(s)
	if !c.Valid() {
		return "", false
	}
	return c, true
}
