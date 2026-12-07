package news

import (
	"context"
	"sort"

	domainnews "github.com/copaurb/futsalpro/backend/internal/domain/news"
	"github.com/copaurb/futsalpro/backend/internal/shared/contract"
)

// fakeRepo es un repositorio en memoria para los tests del caso de uso.
//
// Respeta el filtro de listado (categoria, torneo + globales) y el orden
// is_pinned DESC, published_at_utc DESC, igual que el SQL real.
type fakeRepo struct {
	posts       []domainnews.NewsPost
	tournaments map[string]string // slug -> id
	deleted     []string
	createErr   error
	updateErr   error
}

func newFakeRepo(posts ...domainnews.NewsPost) *fakeRepo {
	return &fakeRepo{
		posts:       posts,
		tournaments: map[string]string{},
	}
}

func (f *fakeRepo) Create(_ context.Context, post domainnews.NewsPost) (domainnews.NewsPost, error) {
	if f.createErr != nil {
		return domainnews.NewsPost{}, f.createErr
	}
	post.ID = "id-" + post.Slug
	f.posts = append(f.posts, post)
	return post, nil
}

func (f *fakeRepo) Update(_ context.Context, post domainnews.NewsPost) (domainnews.NewsPost, error) {
	if f.updateErr != nil {
		return domainnews.NewsPost{}, f.updateErr
	}
	for i, p := range f.posts {
		if p.ID == post.ID {
			f.posts[i] = post
			return post, nil
		}
	}
	return domainnews.NewsPost{}, contract.NotFound("la noticia no existe")
}

func (f *fakeRepo) GetByID(_ context.Context, id string) (domainnews.NewsPost, error) {
	for _, p := range f.posts {
		if p.ID == id {
			return p, nil
		}
	}
	return domainnews.NewsPost{}, contract.NotFound("la noticia no existe")
}

func (f *fakeRepo) GetBySlug(_ context.Context, slug string) (domainnews.NewsPost, error) {
	for _, p := range f.posts {
		if p.Slug == slug {
			return p, nil
		}
	}
	return domainnews.NewsPost{}, contract.NotFound("la noticia no existe")
}

func (f *fakeRepo) Delete(_ context.Context, id string) error {
	for i, p := range f.posts {
		if p.ID == id {
			f.posts = append(f.posts[:i], f.posts[i+1:]...)
			f.deleted = append(f.deleted, id)
			return nil
		}
	}
	return contract.NotFound("la noticia no existe")
}

func (f *fakeRepo) ListPublished(_ context.Context, filter ListFilter) ([]domainnews.NewsPost, int, error) {
	filter = filter.Normalize()

	matches := make([]domainnews.NewsPost, 0, len(f.posts))
	for _, p := range f.posts {
		if !p.IsPublished {
			continue
		}
		if filter.Category != "" && p.Category.String() != filter.Category {
			continue
		}
		if filter.TournamentSlug != "" && !f.matchesTournament(p, filter.TournamentSlug) {
			continue
		}
		matches = append(matches, p)
	}

	sort.SliceStable(matches, func(i, j int) bool {
		if matches[i].IsPinned != matches[j].IsPinned {
			return matches[i].IsPinned
		}
		return matches[i].PublishedAtUTC.After(*matches[j].PublishedAtUTC)
	})

	total := len(matches)
	if filter.Offset >= total {
		return []domainnews.NewsPost{}, total, nil
	}
	end := filter.Offset + filter.Limit
	if end > total {
		end = total
	}
	return matches[filter.Offset:end], total, nil
}

// matchesTournament indica si la noticia es del torneo o global.
func (f *fakeRepo) matchesTournament(p domainnews.NewsPost, slug string) bool {
	if p.TournamentID == nil {
		return true
	}
	return f.tournaments[slug] == *p.TournamentID
}

func (f *fakeRepo) TournamentIDBySlug(_ context.Context, slug string) (string, error) {
	id, ok := f.tournaments[slug]
	if !ok {
		return "", contract.NotFound("el torneo no existe")
	}
	return id, nil
}
