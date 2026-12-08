package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/middleware"
	"github.com/abilliansyah/film-api/internal/service"
)

type stubHandlerListRepo struct {
	lists  map[int64]domain.UserList
	items  map[int64][]domain.ListItem
	likes  map[int64]map[int64]bool
	nextID int64
}

func newStubHandlerListRepo() *stubHandlerListRepo {
	return &stubHandlerListRepo{
		lists:  make(map[int64]domain.UserList),
		items:  make(map[int64][]domain.ListItem),
		likes:  make(map[int64]map[int64]bool),
		nextID: 1,
	}
}

func (s *stubHandlerListRepo) Create(_ context.Context, list domain.UserList) (domain.UserList, error) {
	list.ID = s.nextID
	s.nextID++
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	list.CreatedAt = now
	list.UpdatedAt = now
	list.PosterURLs = []string{}
	list.Author = domain.ReviewAuthor{Username: "alice", DisplayName: "Alice"}
	s.lists[list.ID] = list
	return list, nil
}

func (s *stubHandlerListRepo) Update(_ context.Context, list domain.UserList) (domain.UserList, error) {
	s.lists[list.ID] = list
	return list, nil
}

func (s *stubHandlerListRepo) Delete(_ context.Context, listID int64) error {
	delete(s.lists, listID)
	delete(s.items, listID)
	return nil
}

func (s *stubHandlerListRepo) GetByID(_ context.Context, listID int64, viewerID int64) (domain.UserList, error) {
	l, ok := s.lists[listID]
	if !ok {
		return domain.UserList{}, domain.ErrListNotFound
	}
	l.ItemCount = len(s.items[listID])
	if likers, ok := s.likes[listID]; ok {
		l.LikeCount = len(likers)
		l.LikedByMe = likers[viewerID]
	}
	return l, nil
}

func (s *stubHandlerListRepo) ListItems(_ context.Context, listID int64, ownerUserID int64) ([]domain.ListItem, error) {
	return s.items[listID], nil
}

func (s *stubHandlerListRepo) BrowsePublic(_ context.Context, sort, query string, viewerID int64, limit, offset int) ([]domain.UserList, error) {
	var out []domain.UserList
	for _, l := range s.lists {
		if l.IsPublic {
			out = append(out, l)
		}
	}
	return out, nil
}

func (s *stubHandlerListRepo) ListByUser(_ context.Context, ownerUserID int64, includePrivate bool, viewerID int64, limit, offset int) ([]domain.UserList, error) {
	var out []domain.UserList
	for _, l := range s.lists {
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

func (s *stubHandlerListRepo) PopularLists(_ context.Context, viewerID int64, limit int) ([]domain.UserList, error) {
	var out []domain.UserList
	for _, l := range s.lists {
		if l.IsPublic && len(s.items[l.ID]) > 0 {
			out = append(out, l)
		}
	}
	return out, nil
}

func (s *stubHandlerListRepo) AddItem(_ context.Context, item domain.ListItem) (domain.ListItem, error) {
	item.ID = int64(len(s.items[item.ListID]) + 1)
	item.Position = len(s.items[item.ListID])
	s.items[item.ListID] = append(s.items[item.ListID], item)
	return item, nil
}

func (s *stubHandlerListRepo) RemoveItem(_ context.Context, listID int64, mediaType, mediaSlug string) error {
	existing := s.items[listID]
	next := make([]domain.ListItem, 0, len(existing))
	for _, it := range existing {
		if it.MediaType == mediaType && it.MediaSlug == mediaSlug {
			continue
		}
		next = append(next, it)
	}
	s.items[listID] = next
	return nil
}

func (s *stubHandlerListRepo) ReorderItems(_ context.Context, listID int64, items []domain.ListItemKey) error {
	return nil
}

func (s *stubHandlerListRepo) SetListLike(_ context.Context, userID, listID int64, liked bool) (int, error) {
	if s.likes[listID] == nil {
		s.likes[listID] = make(map[int64]bool)
	}
	if liked {
		s.likes[listID][userID] = true
	} else {
		delete(s.likes[listID], userID)
	}
	return len(s.likes[listID]), nil
}

type mapTokenVerifier struct {
	tokens map[string]int64
}

func (m mapTokenVerifier) VerifySession(_ context.Context, raw string) (middleware.VerifiedSession, error) {
	if id, ok := m.tokens[raw]; ok {
		return middleware.VerifiedSession{UserID: id, SessionID: id}, nil
	}
	return middleware.VerifiedSession{}, domain.ErrInvalidCredentials
}

func TestListHandler(t *testing.T) {
	repo := newStubHandlerListRepo()
	films := &stubHandlerFilmRepo{
		films: map[string]domain.Film{
			"dune-part-two": {ID: 1, Slug: "dune-part-two", Title: "Dune: Part Two", PosterURL: "https://img/dune2.jpg", ReleaseYear: 2024},
		},
	}
	series := &stubHandlerSeriesRepo{series: map[string]domain.Series{}}
	users := &stubHandlerUserLookup{
		users: map[string]domain.User{
			"alice": {ID: 10, Username: "alice", DisplayName: "Alice"},
			"bob":   {ID: 20, Username: "bob", DisplayName: "Bob"},
		},
	}

	svc := service.NewListService(repo, films, series, users)
	h := NewListHandler(svc)
	verifier := mapTokenVerifier{tokens: map[string]int64{"alice-token": 10, "bob-token": 20}}

	r := chi.NewRouter()
	r.Group(func(opt chi.Router) {
		opt.Use(middleware.OptionalAuth(verifier, false))
		h.OptionalAuthRoutes(opt)
	})
	r.Group(func(prot chi.Router) {
		prot.Use(middleware.RequireAuth(verifier, false))
		h.ProtectedRoutes(prot)
	})

	var publicListID int64
	var privateListID int64

	t.Run("POST /lists creates public and private lists with 201", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/lists", bytes.NewBufferString(`{"title":"Top Sci-Fi","description":"My faves","is_public":true,"is_ranked":true}`))
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "alice-token"})
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d, want 201; body = %s", rec.Code, rec.Body.String())
		}
		var created domain.UserList
		if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
			t.Fatalf("decode: %v", err)
		}
		publicListID = created.ID

		reqPriv := httptest.NewRequest(http.MethodPost, "/lists", bytes.NewBufferString(`{"title":"Secret","is_public":false}`))
		reqPriv.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "alice-token"})
		recPriv := httptest.NewRecorder()
		r.ServeHTTP(recPriv, reqPriv)
		if recPriv.Code != http.StatusCreated {
			t.Fatalf("private status = %d, want 201", recPriv.Code)
		}
		var createdPriv domain.UserList
		_ = json.Unmarshal(recPriv.Body.Bytes(), &createdPriv)
		privateListID = createdPriv.ID
	})

	t.Run("GET /lists/me does not collide with /lists/{id} and returns both public & private", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/lists/me", nil)
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "alice-token"})
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
		}
		var mine []domain.UserList
		if err := json.Unmarshal(rec.Body.Bytes(), &mine); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if len(mine) != 2 {
			t.Errorf("len(mine) = %d, want 2", len(mine))
		}
	})

	t.Run("GET /lists/{id} hides private list from non-owner (404) and allows owner (200)", func(t *testing.T) {
		reqAnon := httptest.NewRequest(http.MethodGet, "/lists/2", nil)
		recAnon := httptest.NewRecorder()
		r.ServeHTTP(recAnon, reqAnon)
		if recAnon.Code != http.StatusNotFound {
			t.Errorf("anon private status = %d, want 404", recAnon.Code)
		}

		reqBob := httptest.NewRequest(http.MethodGet, "/lists/2", nil)
		reqBob.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "bob-token"})
		recBob := httptest.NewRecorder()
		r.ServeHTTP(recBob, reqBob)
		if recBob.Code != http.StatusNotFound {
			t.Errorf("bob private status = %d, want 404", recBob.Code)
		}

		reqAlice := httptest.NewRequest(http.MethodGet, "/lists/2", nil)
		reqAlice.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "alice-token"})
		recAlice := httptest.NewRecorder()
		r.ServeHTTP(recAlice, reqAlice)
		if recAlice.Code != http.StatusOK {
			t.Errorf("alice private status = %d, want 200; body = %s", recAlice.Code, recAlice.Body.String())
		}
		_ = privateListID
	})

	t.Run("PATCH /lists/{id} returns 403 for non-owner and 200 for owner", func(t *testing.T) {
		reqBob := httptest.NewRequest(http.MethodPatch, "/lists/1", bytes.NewBufferString(`{"title":"Stolen"}`))
		reqBob.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "bob-token"})
		recBob := httptest.NewRecorder()
		r.ServeHTTP(recBob, reqBob)
		if recBob.Code != http.StatusForbidden {
			t.Errorf("bob patch status = %d, want 403", recBob.Code)
		}

		reqAlice := httptest.NewRequest(http.MethodPatch, "/lists/1", bytes.NewBufferString(`{"title":"Updated Sci-Fi"}`))
		reqAlice.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "alice-token"})
		recAlice := httptest.NewRecorder()
		r.ServeHTTP(recAlice, reqAlice)
		if recAlice.Code != http.StatusOK {
			t.Errorf("alice patch status = %d, want 200; body = %s", recAlice.Code, recAlice.Body.String())
		}
		_ = publicListID
	})

	t.Run("POST /lists/{id}/items, PUT reorder, DELETE item, POST/DELETE like", func(t *testing.T) {
		addReq := httptest.NewRequest(http.MethodPost, "/lists/1/items", bytes.NewBufferString(`{"media_type":"film","media_slug":"dune-part-two","note":"Essential"}`))
		addReq.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "alice-token"})
		addRec := httptest.NewRecorder()
		r.ServeHTTP(addRec, addReq)
		if addRec.Code != http.StatusCreated {
			t.Fatalf("add item status = %d, want 201; body = %s", addRec.Code, addRec.Body.String())
		}

		reorderReq := httptest.NewRequest(http.MethodPut, "/lists/1/reorder", bytes.NewBufferString(`[{"media_type":"film","media_slug":"dune-part-two"}]`))
		reorderReq.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "alice-token"})
		reorderRec := httptest.NewRecorder()
		r.ServeHTTP(reorderRec, reorderReq)
		if reorderRec.Code != http.StatusNoContent {
			t.Fatalf("reorder status = %d, want 204; body = %s", reorderRec.Code, reorderRec.Body.String())
		}

		likeReq := httptest.NewRequest(http.MethodPost, "/lists/1/like", nil)
		likeReq.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "bob-token"})
		likeRec := httptest.NewRecorder()
		r.ServeHTTP(likeRec, likeReq)
		if likeRec.Code != http.StatusOK {
			t.Fatalf("like status = %d, want 200; body = %s", likeRec.Code, likeRec.Body.String())
		}

		unlikeReq := httptest.NewRequest(http.MethodDelete, "/lists/1/like", nil)
		unlikeReq.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "bob-token"})
		unlikeRec := httptest.NewRecorder()
		r.ServeHTTP(unlikeRec, unlikeReq)
		if unlikeRec.Code != http.StatusOK {
			t.Fatalf("unlike status = %d, want 200; body = %s", unlikeRec.Code, unlikeRec.Body.String())
		}

		delItemReq := httptest.NewRequest(http.MethodDelete, "/lists/1/items/film/dune-part-two", nil)
		delItemReq.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "alice-token"})
		delItemRec := httptest.NewRecorder()
		r.ServeHTTP(delItemRec, delItemReq)
		if delItemRec.Code != http.StatusNoContent {
			t.Fatalf("delete item status = %d, want 204", delItemRec.Code)
		}
	})

	t.Run("GET /lists, /users/{username}/lists, /community/popular-lists", func(t *testing.T) {
		for _, path := range []string{"/lists?sort=popular", "/users/alice/lists", "/community/popular-lists"} {
			req := httptest.NewRequest(http.MethodGet, path, nil)
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Errorf("GET %s status = %d, want 200; body = %s", path, rec.Code, rec.Body.String())
			}
		}

		const wantPublicCC = "public, max-age=60, stale-while-revalidate=300"
		const wantPrivateCC = "private, no-store"

		reqAnon := httptest.NewRequest(http.MethodGet, "/community/popular-lists", nil)
		recAnon := httptest.NewRecorder()
		r.ServeHTTP(recAnon, reqAnon)
		if recAnon.Code != http.StatusOK {
			t.Fatalf("anon popular-lists status = %d, want 200", recAnon.Code)
		}
		if got := recAnon.Header().Get("Cache-Control"); got != wantPublicCC {
			t.Errorf("anonymous popular-lists Cache-Control = %q, want %q", got, wantPublicCC)
		}

		reqAuth := httptest.NewRequest(http.MethodGet, "/community/popular-lists", nil)
		reqAuth.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "alice-token"})
		recAuth := httptest.NewRecorder()
		r.ServeHTTP(recAuth, reqAuth)
		if recAuth.Code != http.StatusOK {
			t.Fatalf("auth popular-lists status = %d, want 200", recAuth.Code)
		}
		if got := recAuth.Header().Get("Cache-Control"); got != wantPrivateCC {
			t.Errorf("authenticated popular-lists Cache-Control = %q, want %q", got, wantPrivateCC)
		}

		req404 := httptest.NewRequest(http.MethodGet, "/users/nobody/lists", nil)
		rec404 := httptest.NewRecorder()
		r.ServeHTTP(rec404, req404)
		if rec404.Code != http.StatusNotFound {
			t.Errorf("GET /users/nobody/lists status = %d, want 404", rec404.Code)
		}
	})

	t.Run("DELETE /lists/{id} returns 403 for non-owner and 204 for owner", func(t *testing.T) {
		reqBob := httptest.NewRequest(http.MethodDelete, "/lists/1", nil)
		reqBob.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "bob-token"})
		recBob := httptest.NewRecorder()
		r.ServeHTTP(recBob, reqBob)
		if recBob.Code != http.StatusForbidden {
			t.Errorf("bob delete status = %d, want 403", recBob.Code)
		}

		reqAlice := httptest.NewRequest(http.MethodDelete, "/lists/1", nil)
		reqAlice.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "alice-token"})
		recAlice := httptest.NewRecorder()
		r.ServeHTTP(recAlice, reqAlice)
		if recAlice.Code != http.StatusNoContent {
			t.Errorf("alice delete status = %d, want 204", recAlice.Code)
		}
	})
}
