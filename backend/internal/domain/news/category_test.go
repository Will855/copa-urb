package news

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCategoryValid(t *testing.T) {
	for _, c := range AllCategories() {
		assert.True(t, c.Valid(), "la categoria %s deberia ser valida", c)
	}
}

func TestParseCategory(t *testing.T) {
	t.Run("categoria valida", func(t *testing.T) {
		c, ok := ParseCategory("TORNEO")
		require.True(t, ok)
		assert.Equal(t, CategoryTorneo, c)
	})

	t.Run("categoria invalida", func(t *testing.T) {
		_, ok := ParseCategory("OTRA")
		assert.False(t, ok)
	})

	t.Run("categoria vacia", func(t *testing.T) {
		_, ok := ParseCategory("")
		assert.False(t, ok)
	})

	t.Run("categoria con espacios", func(t *testing.T) {
		_, ok := ParseCategory(" AVISO ")
		assert.False(t, ok)
	})
}

func TestAllCategoriesCubreElCatalogo(t *testing.T) {
	assert.Len(t, AllCategories(), 4)
	assert.Contains(t, AllCategories(), CategoryAviso)
	assert.Contains(t, AllCategories(), CategoryTorneo)
	assert.Contains(t, AllCategories(), CategoryResultado)
	assert.Contains(t, AllCategories(), CategoryDisciplina)
}

func TestErrInvalidCategory(t *testing.T) {
	err := ErrInvalidCategory("OTRA")
	require.NotNil(t, err)
	assert.Equal(t, "VALIDATION_ERROR", err.Code)
	assert.Equal(t, "OTRA", err.Details["value"])
}
