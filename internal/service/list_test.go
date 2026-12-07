package service_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/service"
)

type fakeListRepo struct {
	lists          map[int64]domain.UserList
	items          map[int64][]domain.ListItem
	likes          map[int64]map[int64]bool
	nextID         int64
	lastIncludePrv bool
	lastSort       string
	lastQuery      string
	lastReordered  []domain.ListItemKey
}

func newFakeListRepo() *fakeListRepo {
	return &fakeListRepo{
		lists:  make(map[int64]domain.UserList),
		items:  make(map[int64][]domain.ListItem),
		likes:  make(map[int64]map[int64]bool),
		nextID: 1,
	}
}

func (f *fakeListRepo) Create(_ context.Context, list domain.UserList) (domain.UserList, error) {
	list.ID = f.nextID
	f.nextID++
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	list.CreatedAt = now
	list.UpdatedAt = now
	list.PosterURLs = []string{}
	f.lists[list.ID] = list
	return list, nil
}

func (f *fakeListRepo) Update(_ context.Context, list domain.UserList) (domain.UserList, error) {
	if _, ok := f.lists[list.ID]; !ok {
		return domain.UserList{}, domain.ErrListNotFound
	}
	f.lists[list.ID] = list
	return list, nil
}

func (f *fakeListRepo) Delete(_ context.Context, listID int64) error {
	delete(f.lists, listID)
	delete(f.items, listID)
	return nil
}

func (f *fakeListRepo) GetByID(_ context.Context, listID int64, viewerID int64) (domain.UserList, error) {
	l, ok := f.lists[listID]
	if !ok {
		return domain.UserList{}, domain.ErrListNotFound
	}
	l.ItemCount = len(f.items[listID])
	if likers, ok := f.likes[listID]; ok {
		l.LikeCount = len(likers)
		l.LikedByMe = likers[viewerID]
	}
	return l, nil
}

func (f *fakeListRepo) ListItems(_ context.Context, listID int64, ownerUserID int64) ([]domain.ListItem, error) {
	return f.items[listID], nil
}

func (f *fakeListRepo) BrowsePublic(_ context.Context, sort, query string, viewerID int64, limit, offset int) ([]domain.UserList, error) {
	f.lastSort = sort
	f.lastQuery = query
	var out []domain.UserList
	for _, l := range f.lists {
		if l.IsPublic {
			out = append(out, l)
		}
	}
	return out, nil
}

func (f *fakeListRepo) ListByUser(_ context.Context, ownerUserID int64, includePrivate bool, viewerID int64, limit, offset int) ([]domain.UserList, error) {
	f.lastIncludePrv = includePrivate
	var out []domain.UserList
	for _, l := range f.lists {
		if l.UserID != ownerUserID {
			continue
		}
		if !includePrivate && !l.IsPublic {
			continue
		}
		out = append(out, l)
	}
	return out, nil
}

func (f *fakeListRepo) PopularLists(_ context.Context, viewerID int64, limit int) ([]domain.UserList, error) {
	var out []domain.UserList
	for _, l := range f.lists {
		if l.IsPublic && len(f.items[l.ID]) > 0 {
			out = append(out, l)
		}
	}
	return out, nil
}

func (f *fakeListRepo) AddItem(_ context.Context, item domain.ListItem) (domain.ListItem, error) {
	existing := f.items[item.ListID]
	for i := range existing {
		if existing[i].MediaType == item.MediaType && existing[i].MediaSlug == item.MediaSlug {
			existing[i].Note = item.Note
			f.items[item.ListID] = existing
			return existing[i], nil
		}
	}
	item.ID = int64(len(existing) + 1)
	item.Position = len(existing)
	f.items[item.ListID] = append(existing, item)
	return item, nil
}

func (f *fakeListRepo) RemoveItem(_ context.Context, listID int64, mediaType, mediaSlug string) error {
	existing := f.items[listID]
	filtered := make([]domain.ListItem, 0, len(existing))
	for _, it := range existing {
		if it.MediaType == mediaType && it.MediaSlug == mediaSlug {
			continue
		}
		filtered = append(filtered, it)
	}
	f.items[listID] = filtered
	return nil
}

func (f *fakeListRepo) ReorderItems(_ context.Context, listID int64, items []domain.ListItemKey) error {
	f.lastReordered = items
	return nil
}

func (f *fakeListRepo) SetListLike(_ context.Context, userID, listID int64, liked bool) (int, error) {
	if f.likes[listID] == nil {
		f.likes[listID] = make(map[int64]bool)
	}
	if liked {
		f.likes[listID][userID] = true
	} else {
		delete(f.likes[listID], userID)
	}
	return len(f.likes[listID]), nil
}

type stubListUserLookup struct {
	byUsername map[string]domain.User
}

func (s *stubListUserLookup) ByUsername(_ context.Context, username string) (domain.User, error) {
	u, ok := s.byUsername[domain.NormalizeUsername(username)]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}
	return u, nil
}

func newTestListService() (*service.ListService, *fakeListRepo) {
	repo := newFakeListRepo()
	films := &stubLogFilmRepo{
		films: map[string]domain.Film{
			"dune-part-two": {ID: 1, Slug: "dune-part-two", Title: "Dune: Part Two", PosterURL: "https://img/dune2.jpg", ReleaseYear: 2024},
		},
	}
	series := &stubLogSeriesRepo{
		series: map[string]domain.Series{
			"severed": {ID: 2, Slug: "severed", Title: "Severed", PosterPath: "https://img/sev.jpg", FirstAirYear: 2022},
		},
	}
	users := &stubListUserLookup{
		byUsername: map[string]domain.User{
			"alice": {ID: 10, Username: "alice", DisplayName: "Alice"},
			"bob":   {ID: 20, Username: "bob", DisplayName: "Bob"},
		},
	}
	return service.NewListService(repo, films, series, users), repo
}

func TestListService_CreateValidation(t *testing.T) {
	svc, _ := newTestListService()
	ctx := context.Background()

	t.Run("empty title rejected", func(t *testing.T) {
		_, err := svc.Create(ctx, 10, service.ListInput{Title: "   ", IsPublic: true})
		if !errors.Is(err, service.ErrInvalidList) {
			t.Fatalf("err = %v, want ErrInvalidList", err)
		}
	})

	t.Run("title over 120 runes rejected", func(t *testing.T) {
		_, err := svc.Create(ctx, 10, service.ListInput{Title: strings.Repeat("a", 121), IsPublic: true})
		if !errors.Is(err, service.ErrInvalidList) {
			t.Fatalf("err = %v, want ErrInvalidList", err)
		}
	})

	t.Run("description over 2000 runes rejected", func(t *testing.T) {
		_, err := svc.Create(ctx, 10, service.ListInput{
			Title:       "Sci-Fi Greats",
			Description: strings.Repeat("d", 2001),
			IsPublic:    true,
		})
		if !errors.Is(err, service.ErrInvalidList) {
			t.Fatalf("err = %v, want ErrInvalidList", err)
		}
	})

	t.Run("valid list created", func(t *testing.T) {
		created, err := svc.Create(ctx, 10, service.ListInput{
			Title:       "  Sci-Fi Greats  ",
			Description: "  Best sci-fi films  ",
			IsPublic:    true,
			IsRanked:    true,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if created.Title != "Sci-Fi Greats" || created.Description != "Best sci-fi films" || !created.IsPublic || !created.IsRanked {
			t.Errorf("unexpected created list: %+v", created)
		}
	})
}

func TestListService_PrivacyAndOwnership(t *testing.T) {
	svc, _ := newTestListService()
	ctx := context.Background()

	priv, err := svc.Create(ctx, 10, service.ListInput{Title: "Secret Picks", IsPublic: false})
	if err != nil {
		t.Fatalf("create private list: %v", err)
	}
	pub, err := svc.Create(ctx, 10, service.ListInput{Title: "Public Picks", IsPublic: true})
	if err != nil {
		t.Fatalf("create public list: %v", err)
	}

	t.Run("private list detail returns ErrListNotFound for non-owner and anon", func(t *testing.T) {
		if _, err := svc.GetDetail(ctx, priv.ID, 0); !errors.Is(err, domain.ErrListNotFound) {
			t.Errorf("anon err = %v, want ErrListNotFound", err)
		}
		if _, err := svc.GetDetail(ctx, priv.ID, 20); !errors.Is(err, domain.ErrListNotFound) {
			t.Errorf("non-owner err = %v, want ErrListNotFound", err)
		}
		detail, err := svc.GetDetail(ctx, priv.ID, 10)
		if err != nil {
			t.Fatalf("owner err = %v, want nil", err)
		}
		if detail.Title != "Secret Picks" || detail.Items == nil {
			t.Errorf("unexpected owner detail: %+v", detail)
		}
	})

	t.Run("ListByUsername includes private only for owner", func(t *testing.T) {
		listsForAnon, err := svc.ListByUsername(ctx, "alice", 0, 20, 0)
		if err != nil {
			t.Fatalf("anon error: %v", err)
		}
		if len(listsForAnon) != 1 || listsForAnon[0].ID != pub.ID {
			t.Errorf("anon got %d lists, want only public", len(listsForAnon))
		}

		listsForOther, err := svc.ListByUsername(ctx, "alice", 20, 20, 0)
		if err != nil {
			t.Fatalf("other error: %v", err)
		}
		if len(listsForOther) != 1 {
			t.Errorf("other got %d lists, want 1", len(listsForOther))
		}

		listsForOwner, err := svc.ListByUsername(ctx, "alice", 10, 20, 0)
		if err != nil {
			t.Fatalf("owner error: %v", err)
		}
		if len(listsForOwner) != 2 {
			t.Errorf("owner got %d lists, want 2", len(listsForOwner))
		}
	})

	t.Run("non-owner cannot update, delete, add, remove, or reorder", func(t *testing.T) {
		newTitle := "Hacked"
		if _, err := svc.Update(ctx, 20, pub.ID, service.ListPatchInput{Title: &newTitle}); !errors.Is(err, domain.ErrForbidden) {
			t.Errorf("Update err = %v, want ErrForbidden", err)
		}
		if err := svc.Delete(ctx, 20, pub.ID); !errors.Is(err, domain.ErrForbidden) {
			t.Errorf("Delete err = %v, want ErrForbidden", err)
		}
		if _, err := svc.AddItem(ctx, 20, pub.ID, "film", "dune-part-two", ""); !errors.Is(err, domain.ErrForbidden) {
			t.Errorf("AddItem err = %v, want ErrForbidden", err)
		}
		if err := svc.RemoveItem(ctx, 20, pub.ID, "film", "dune-part-two"); !errors.Is(err, domain.ErrForbidden) {
			t.Errorf("RemoveItem err = %v, want ErrForbidden", err)
		}
		if err := svc.ReorderItems(ctx, 20, pub.ID, []domain.ListItemKey{{MediaType: "film", MediaSlug: "dune-part-two"}}); !errors.Is(err, domain.ErrForbidden) {
			t.Errorf("ReorderItems err = %v, want ErrForbidden", err)
		}
	})

	t.Run("cannot like private list", func(t *testing.T) {
		if _, err := svc.ToggleLike(ctx, 20, priv.ID, true); !errors.Is(err, domain.ErrListNotFound) {
			t.Errorf("non-owner like private err = %v, want ErrListNotFound", err)
		}
		if _, err := svc.ToggleLike(ctx, 10, priv.ID, true); !errors.Is(err, domain.ErrListNotFound) {
			t.Errorf("owner like private err = %v, want ErrListNotFound", err)
		}
		cnt, err := svc.ToggleLike(ctx, 20, pub.ID, true)
		if err != nil || cnt != 1 {
			t.Fatalf("like public got (%d, %v), want (1, nil)", cnt, err)
		}
	})
}

func TestListService_AddItemValidationAndSnapshot(t *testing.T) {
	svc, _ := newTestListService()
	ctx := context.Background()

	list, err := svc.Create(ctx, 10, service.ListInput{Title: "Favorites", IsPublic: true})
	if err != nil {
		t.Fatalf("create list: %v", err)
	}

	t.Run("invalid media type rejected", func(t *testing.T) {
		_, err := svc.AddItem(ctx, 10, list.ID, "podcast", "foo", "")
		if !errors.Is(err, domain.ErrInvalidMediaType) {
			t.Errorf("err = %v, want ErrInvalidMediaType", err)
		}
	})

	t.Run("note over 500 runes rejected", func(t *testing.T) {
		_, err := svc.AddItem(ctx, 10, list.ID, "film", "dune-part-two", strings.Repeat("x", 501))
		if !errors.Is(err, service.ErrInvalidList) {
			t.Errorf("err = %v, want ErrInvalidList", err)
		}
	})

	t.Run("missing media returns ErrMediaNotFound", func(t *testing.T) {
		_, err := svc.AddItem(ctx, 10, list.ID, "film", "nonexistent", "")
		if !errors.Is(err, domain.ErrMediaNotFound) {
			t.Errorf("err = %v, want ErrMediaNotFound", err)
		}
	})

	t.Run("valid film and series populate snapshot", func(t *testing.T) {
		filmItem, err := svc.AddItem(ctx, 10, list.ID, "film", "dune-part-two", "  Must watch in IMAX  ")
		if err != nil {
			t.Fatalf("add film: %v", err)
		}
		if filmItem.Title != "Dune: Part Two" || filmItem.PosterURL != "https://img/dune2.jpg" || filmItem.ReleaseYear != 2024 || filmItem.Note != "Must watch in IMAX" {
			t.Errorf("unexpected film item: %+v", filmItem)
		}

		serItem, err := svc.AddItem(ctx, 10, list.ID, "series", "severed", "")
		if err != nil {
			t.Fatalf("add series: %v", err)
		}
		if serItem.Title != "Severed" || serItem.PosterURL != "https://img/sev.jpg" || serItem.ReleaseYear != 2022 {
			t.Errorf("unexpected series item: %+v", serItem)
		}
	})
}
