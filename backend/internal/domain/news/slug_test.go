package news

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNormalizeSlug(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"minusculas", "Reglamento Copa 2026", "reglamento-copa-2026"},
		{"acentos", "Cambio de Horario por Lluvia", "cambio-de-horario-por-lluvia"},
		{"acentos explicitos", "Árbitros y Normativa", "arbitros-y-normativa"},
		{"enye", "Año 2026 Ñandú", "ano-2026-nandu"},
		{"espacios multiples", "  hello    world  ", "hello-world"},
		{"guiones bajos", "hello_world", "hello-world"},
		{"guiones existentes", "hello--world", "hello-world"},
		{"simbolos", "!!!hola???", "hola"},
		{"guiones extremes", "--hola--", "hola"},
		{"vacio", "   ", ""},
		{"solo simbolos", "***", ""},
		{"ya normalizado", "copa-2026", "copa-2026"},
		{"con numeros", "Jornada 3", "jornada-3"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, NormalizeSlug(tc.in))
		})
	}
}

func TestNormalizeSlugEsIdempotente(t *testing.T) {
	once := NormalizeSlug("Cambio de Horario por Lluvia Ácil")
	assert.Equal(t, once, NormalizeSlug(once))
}

func TestValidateSlug(t *testing.T) {
	t.Run("slug valido", func(t *testing.T) {
		require.Nil(t, ValidateSlug("reglamento-copa-2026"))
	})

	t.Run("slug vacio", func(t *testing.T) {
		err := ValidateSlug("")
		require.NotNil(t, err)
		assert.Equal(t, "VALIDATION_ERROR", err.Code)
	})

	t.Run("slug muy corto", func(t *testing.T) {
		err := ValidateSlug("ab")
		require.NotNil(t, err)
		assert.Equal(t, "VALIDATION_ERROR", err.Code)
	})

	t.Run("slug con mayusculas", func(t *testing.T) {
		err := ValidateSlug("Reglamento")
		require.NotNil(t, err)
	})

	t.Run("slug con espacios", func(t *testing.T) {
		err := ValidateSlug("hola mundo")
		require.NotNil(t, err)
	})

	t.Run("guion al inicio", func(t *testing.T) {
		err := ValidateSlug("-hola")
		require.NotNil(t, err)
	})

	t.Run("guiones consecutivos", func(t *testing.T) {
		err := ValidateSlug("hola--mundo")
		require.NotNil(t, err)
	})
}

func TestValidateSlugMuyLargo(t *testing.T) {
	long := ""
	for i := 0; i < SlugMaxLength+10; i++ {
		long += "a"
	}
	err := ValidateSlug(long)
	require.NotNil(t, err)
	assert.Equal(t, "VALIDATION_ERROR", err.Code)
}
