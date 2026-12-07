package repository_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/repository"
)

var listCols = []string{
	"id", "user_id", "title", "description", "is_public", "is_ranked",
	"created_at", "updated_at", "username", "display_name",
	"item_count", "like_count", "liked_by_me",
}

func TestListStore_CreateAndGetByID(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	store := repository.NewListStore(db)
	ctx := context.Background()
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)

	mock.ExpectExec(`INSERT INTO user_lists`).
		WithArgs(int64(10), "Sci-Fi Classics", "Top sci-fi", true, true).
		WillReturnResult(sqlmock.NewResult(5, 1))

	mock.ExpectQuery(`FROM user_lists l`).
		WithArgs(int64(10), int64(5)).
		WillReturnRows(sqlmock.NewRows(listCols).AddRow(
			5, 10, "Sci-Fi Classics", "Top sci-fi", true, true,
			now, now, "alice", "Alice", 0, 0, false,
		))

	mock.ExpectQuery(`FROM user_list_items`).
		WithArgs(int64(5)).
		WillReturnRows(sqlmock.NewRows([]string{"list_id", "poster_url"}))

	created, err := store.Create(ctx, domain.UserList{
		UserID:      10,
		Title:       "Sci-Fi Classics",
		Description: "Top sci-fi",
		IsPublic:    true,
		IsRanked:    true,
	})
	if err != nil {
		t.Fatalf("Create error: %v", err)
	}
	if created.ID != 5 || created.Author.Username != "alice" || len(created.PosterURLs) != 0 {
		t.Errorf("unexpected created list: %+v", created)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestListStore_GetByID_NotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	store := repository.NewListStore(db)
	mock.ExpectQuery(`FROM user_lists l`).
		WithArgs(int64(0), int64(999)).
		WillReturnRows(sqlmock.NewRows(listCols))

	_, err = store.GetByID(context.Background(), 999, 0)
	if !errors.Is(err, domain.ErrListNotFound) {
		t.Fatalf("err = %v, want ErrListNotFound", err)
	}
}

func TestListStore_ListItems_IncludesOwnerRatingAndLiked(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	store := repository.NewListStore(db)
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)

	rows := sqlmock.NewRows([]string{
		"id", "list_id", "media_type", "media_slug", "title", "poster_url",
		"release_year", "position", "note", "added_at", "owner_rating", "owner_liked",
	}).
		AddRow(1, 5, "film", "dune-part-two", "Dune: Part Two", "https://img/dune2.jpg", 2024, 0, "Masterpiece", now, int64(9), true).
		AddRow(2, 5, "series", "severed", "Severed", "https://img/sev.jpg", 2022, 1, "", now, nil, false)

	mock.ExpectQuery(`LEFT JOIN user_media_logs l ON l\.user_id = \? AND l\.media_type = i\.media_type AND l\.media_slug = i\.media_slug`).
		WithArgs(int64(10), int64(5)).
		WillReturnRows(rows)

	items, err := store.ListItems(context.Background(), 5, 10)
	if err != nil {
		t.Fatalf("ListItems error: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("len(items) = %d, want 2", len(items))
	}
	if items[0].OwnerRating == nil || *items[0].OwnerRating != 4.5 || !items[0].OwnerLiked {
		t.Errorf("item[0] rating/liked = (%v, %v), want (4.5, true)", items[0].OwnerRating, items[0].OwnerLiked)
	}
	if items[1].OwnerRating != nil || items[1].OwnerLiked {
		t.Errorf("item[1] rating/liked = (%v, %v), want (nil, false)", items[1].OwnerRating, items[1].OwnerLiked)
	}
}

func TestListStore_BrowsePublic_BatchLoadsUpTo4Posters(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	store := repository.NewListStore(db)
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)

	mock.ExpectQuery(`WHERE l\.is_public = 1 AND l\.title LIKE \? ORDER BY like_count DESC, l\.updated_at DESC LIMIT \? OFFSET \?`).
		WithArgs(int64(42), "%sci%", 20, 0).
		WillReturnRows(sqlmock.NewRows(listCols).
			AddRow(5, 10, "Sci-Fi", "", true, false, now, now, "alice", "Alice", 5, 12, true).
			AddRow(6, 20, "Sci-Fi 2", "", true, false, now, now, "bob", "Bob", 1, 3, false))

	mock.ExpectQuery(`FROM user_list_items WHERE list_id IN \(\?,\?\)`).
		WithArgs(int64(5), int64(6)).
		WillReturnRows(sqlmock.NewRows([]string{"list_id", "poster_url"}).
			AddRow(5, "p1").
			AddRow(5, "p2").
			AddRow(5, "p3").
			AddRow(5, "p4").
			AddRow(5, "p5"). // should be capped at 4
			AddRow(6, "q1"))

	lists, err := store.BrowsePublic(context.Background(), "popular", "sci", 42, 20, 0)
	if err != nil {
		t.Fatalf("BrowsePublic error: %v", err)
	}
	if len(lists) != 2 {
		t.Fatalf("len(lists) = %d, want 2", len(lists))
	}
	if len(lists[0].PosterURLs) != 4 {
		t.Errorf("list[0] posters = %v, want 4", lists[0].PosterURLs)
	}
	if len(lists[1].PosterURLs) != 1 || lists[1].PosterURLs[0] != "q1" {
		t.Errorf("list[1] posters = %v, want [q1]", lists[1].PosterURLs)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestListStore_AddItemAndReorderAndLike(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	store := repository.NewListStore(db)
	ctx := context.Background()
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)

	t.Run("AddItem auto-assigns next position and bumps updated_at", func(t *testing.T) {
		mock.ExpectQuery(`SELECT COALESCE\(MAX\(position\), -1\) \+ 1 FROM user_list_items WHERE list_id = \?`).
			WithArgs(int64(5)).
			WillReturnRows(sqlmock.NewRows([]string{"next_pos"}).AddRow(2))

		mock.ExpectExec(`INSERT INTO user_list_items`).
			WithArgs(int64(5), "film", "dune-part-two", "Dune: Part Two", "https://img/dune2.jpg", 2024, 2, "Great").
			WillReturnResult(sqlmock.NewResult(9, 1))

		mock.ExpectExec(`UPDATE user_lists SET updated_at = CURRENT_TIMESTAMP WHERE id = \?`).
			WithArgs(int64(5)).
			WillReturnResult(sqlmock.NewResult(0, 1))

		mock.ExpectQuery(`FROM user_list_items WHERE list_id = \? AND media_type = \? AND media_slug = \?`).
			WithArgs(int64(5), "film", "dune-part-two").
			WillReturnRows(sqlmock.NewRows([]string{
				"id", "list_id", "media_type", "media_slug", "title", "poster_url",
				"release_year", "position", "note", "added_at",
			}).AddRow(9, 5, "film", "dune-part-two", "Dune: Part Two", "https://img/dune2.jpg", 2024, 2, "Great", now))

		saved, err := store.AddItem(ctx, domain.ListItem{
			ListID:      5,
			MediaType:   "film",
			MediaSlug:   "dune-part-two",
			Title:       "Dune: Part Two",
			PosterURL:   "https://img/dune2.jpg",
			ReleaseYear: 2024,
			Note:        "Great",
		})
		if err != nil {
			t.Fatalf("AddItem error: %v", err)
		}
		if saved.ID != 9 || saved.Position != 2 {
			t.Errorf("unexpected saved item: %+v", saved)
		}
	})

	t.Run("ReorderItems runs inside transaction", func(t *testing.T) {
		mock.ExpectBegin()
		mock.ExpectExec(`UPDATE user_list_items SET position = \? WHERE list_id = \? AND media_type = \? AND media_slug = \?`).
			WithArgs(0, int64(5), "series", "severed").
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectExec(`UPDATE user_list_items SET position = \? WHERE list_id = \? AND media_type = \? AND media_slug = \?`).
			WithArgs(1, int64(5), "film", "dune-part-two").
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectExec(`UPDATE user_lists SET updated_at = CURRENT_TIMESTAMP WHERE id = \?`).
			WithArgs(int64(5)).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()

		err := store.ReorderItems(ctx, 5, []domain.ListItemKey{
			{MediaType: "series", MediaSlug: "severed"},
			{MediaType: "film", MediaSlug: "dune-part-two"},
		})
		if err != nil {
			t.Fatalf("ReorderItems error: %v", err)
		}
	})

	t.Run("SetListLike inserts or deletes and returns count", func(t *testing.T) {
		mock.ExpectExec(`INSERT IGNORE INTO list_likes`).
			WithArgs(int64(42), int64(5)).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectQuery(`SELECT COUNT\(\*\) FROM list_likes WHERE list_id = \?`).
			WithArgs(int64(5)).
			WillReturnRows(sqlmock.NewRows([]string{"cnt"}).AddRow(3))

		cnt, err := store.SetListLike(ctx, 42, 5, true)
		if err != nil || cnt != 3 {
			t.Fatalf("SetListLike(true) = (%d, %v), want (3, nil)", cnt, err)
		}

		mock.ExpectExec(`DELETE FROM list_likes WHERE user_id = \? AND list_id = \?`).
			WithArgs(int64(42), int64(5)).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectQuery(`SELECT COUNT\(\*\) FROM list_likes WHERE list_id = \?`).
			WithArgs(int64(5)).
			WillReturnRows(sqlmock.NewRows([]string{"cnt"}).AddRow(2))

		cnt, err = store.SetListLike(ctx, 42, 5, false)
		if err != nil || cnt != 2 {
			t.Fatalf("SetListLike(false) = (%d, %v), want (2, nil)", cnt, err)
		}
	})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}
