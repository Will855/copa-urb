package news

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPublishFijaPublishedAt(t *testing.T) {
	post := NewsPost{ID: "n1", Slug: "aviso-1"}
	now := time.Date(2026, 12, 3, 15, 30, 0, 0, time.UTC)

	require.Nil(t, post.Publish(now))
	assert.True(t, post.IsPublished)
	require.NotNil(t, post.PublishedAtUTC)
	assert.Equal(t, now, *post.PublishedAtUTC)
	assert.Equal(t, time.UTC, post.PublishedAtUTC.Location())
}

func TestUnpublishDejaPublishedAtNil(t *testing.T) {
	post := NewsPost{ID: "n1", Slug: "aviso-1"}
	now := time.Date(2026, 12, 3, 15, 30, 0, 0, time.UTC)

	require.Nil(t, post.Publish(now))
	post.Unpublish()

	assert.False(t, post.IsPublished)
	assert.Nil(t, post.PublishedAtUTC)
	assert.Nil(t, post.CheckPublishInvariant())
}

func TestPublishSinSlugFalla(t *testing.T) {
	post := NewsPost{ID: "n1"}
	err := post.Publish(time.Now())
	require.NotNil(t, err)
	assert.Equal(t, "VALIDATION_ERROR", err.Code)
}

func TestPublishConFechaCeroFalla(t *testing.T) {
	post := NewsPost{ID: "n1", Slug: "aviso-1"}
	err := post.Publish(time.Time{})
	require.NotNil(t, err)
	assert.Equal(t, "VALIDATION_ERROR", err.Code)
}

// TestInvariantePublishRespetaElCheckDeLaBD documenta la equivalencia
// entre la invariante del dominio y el CHECK chk_news_published_at:
//
//	(is_published = FALSE) OR (published_at_utc IS NOT NULL)
func TestInvariantePublishRespetaElCheckDeLaBD(t *testing.T) {
	t.Run("publicada exige fecha", func(t *testing.T) {
		post := NewsPost{IsPublished: true, PublishedAtUTC: nil}
		err := post.CheckPublishInvariant()
		require.NotNil(t, err)
		assert.Equal(t, "INVALID_STATE", err.Code)
	})

	t.Run("no publicada no admite fecha", func(t *testing.T) {
		now := time.Now()
		post := NewsPost{IsPublished: false, PublishedAtUTC: &now}
		err := post.CheckPublishInvariant()
		require.NotNil(t, err)
		assert.Equal(t, "INVALID_STATE", err.Code)
	})

	t.Run("borrador es valido", func(t *testing.T) {
		post := NewsPost{IsPublished: false, PublishedAtUTC: nil}
		assert.Nil(t, post.CheckPublishInvariant())
	})
}

func TestCicloPublishUnpublish(t *testing.T) {
	post := NewsPost{ID: "n1", Slug: "aviso-1"}
	t1 := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)

	require.Nil(t, post.Publish(t1))
	require.NotNil(t, post.PublishedAtUTC)
	assert.Equal(t, t1, *post.PublishedAtUTC)

	post.Unpublish()
	assert.Nil(t, post.PublishedAtUTC)

	t2 := t1.Add(24 * time.Hour)
	require.Nil(t, post.Publish(t2))
	assert.Equal(t, t2, *post.PublishedAtUTC)
}
