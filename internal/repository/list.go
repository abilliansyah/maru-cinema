package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/service"
)

// ListStore is a MySQL-backed service.ListRepository.
type ListStore struct {
	db *sql.DB
}

// NewListStore constructs a ListStore.
func NewListStore(db *sql.DB) *ListStore {
	return &ListStore{db: db}
}

var _ service.ListRepository = (*ListStore)(nil)

const listSelectCols = `
	SELECT l.id, l.user_id, l.title, COALESCE(l.description, ''), l.is_public, l.is_ranked,
	       l.created_at, l.updated_at, u.username, u.display_name,
	       (SELECT COUNT(*) FROM user_list_items li WHERE li.list_id = l.id) AS item_count,
	       (SELECT COUNT(*) FROM list_likes ll WHERE ll.list_id = l.id) AS like_count,
	       EXISTS(SELECT 1 FROM list_likes ll2 WHERE ll2.list_id = l.id AND ll2.user_id = ?) AS liked_by_me
	FROM user_lists l
	JOIN users u ON u.id = l.user_id`

// Create inserts a new custom list and returns the persisted record.
func (s *ListStore) Create(ctx context.Context, list domain.UserList) (domain.UserList, error) {
	const query = `
		INSERT INTO user_lists (user_id, title, description, is_public, is_ranked)
		VALUES (?, ?, ?, ?, ?)`

	res, err := s.db.ExecContext(ctx, query, list.UserID, list.Title, list.Description, list.IsPublic, list.IsRanked)
	if err != nil {
		return domain.UserList{}, fmt.Errorf("creating list: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return domain.UserList{}, fmt.Errorf("reading created list id: %w", err)
	}
	return s.GetByID(ctx, id, list.UserID)
}

// Update updates a list's metadata and returns the updated record.
func (s *ListStore) Update(ctx context.Context, list domain.UserList) (domain.UserList, error) {
	const query = `
		UPDATE user_lists
		SET title = ?, description = ?, is_public = ?, is_ranked = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?`

	if _, err := s.db.ExecContext(ctx, query, list.Title, list.Description, list.IsPublic, list.IsRanked, list.ID); err != nil {
		return domain.UserList{}, fmt.Errorf("updating list: %w", err)
	}
	return s.GetByID(ctx, list.ID, list.UserID)
}

// Delete removes a list by ID.
func (s *ListStore) Delete(ctx context.Context, listID int64) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM user_lists WHERE id = ?`, listID); err != nil {
		return fmt.Errorf("deleting list: %w", err)
	}
	return nil
}

// GetByID loads a single list with author, counts, liked_by_me, and up to 4 preview posters.
func (s *ListStore) GetByID(ctx context.Context, listID int64, viewerID int64) (domain.UserList, error) {
	query := listSelectCols + ` WHERE l.id = ?`
	var list domain.UserList
	err := s.db.QueryRowContext(ctx, query, viewerID, listID).Scan(
		&list.ID, &list.UserID, &list.Title, &list.Description, &list.IsPublic, &list.IsRanked,
		&list.CreatedAt, &list.UpdatedAt, &list.Author.Username, &list.Author.DisplayName,
		&list.ItemCount, &list.LikeCount, &list.LikedByMe,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.UserList{}, domain.ErrListNotFound
	}
	if err != nil {
		return domain.UserList{}, fmt.Errorf("loading list: %w", err)
	}
	lists := []domain.UserList{list}
	if err := s.attachPreviewPosters(ctx, lists); err != nil {
		return domain.UserList{}, err
	}
	return lists[0], nil
}

// ListItems returns all items in a list ordered by position and added_at, joined with owner's rating & liked flag.
func (s *ListStore) ListItems(ctx context.Context, listID int64, ownerUserID int64) ([]domain.ListItem, error) {
	const query = `
		SELECT i.id, i.list_id, i.media_type, i.media_slug, i.title, COALESCE(i.poster_url, ''),
		       i.release_year, i.position, COALESCE(i.note, ''), i.added_at,
		       l.rating, COALESCE(l.liked, 0)
		FROM user_list_items i
		LEFT JOIN user_media_logs l
			ON l.user_id = ? AND l.media_type = i.media_type AND l.media_slug = i.media_slug
		WHERE i.list_id = ?
		ORDER BY i.position ASC, i.added_at ASC`

	rows, err := s.db.QueryContext(ctx, query, ownerUserID, listID)
	if err != nil {
		return nil, fmt.Errorf("listing list items: %w", err)
	}
	defer rows.Close()

	items := make([]domain.ListItem, 0)
	for rows.Next() {
		var it domain.ListItem
		var ratingNull sql.NullInt64
		if err := rows.Scan(
			&it.ID, &it.ListID, &it.MediaType, &it.MediaSlug, &it.Title, &it.PosterURL,
			&it.ReleaseYear, &it.Position, &it.Note, &it.AddedAt,
			&ratingNull, &it.OwnerLiked,
		); err != nil {
			return nil, fmt.Errorf("scanning list item: %w", err)
		}
		if ratingNull.Valid {
			step := uint8(ratingNull.Int64)
			it.OwnerRating = domain.HalfStepsToRating(&step)
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating list items: %w", err)
	}
	return items, nil
}

// BrowsePublic returns public lists with optional title filter, sorted by popularity or recency, with batch-loaded preview posters.
func (s *ListStore) BrowsePublic(ctx context.Context, sort, query string, viewerID int64, limit, offset int) ([]domain.UserList, error) {
	wheres := []string{"l.is_public = 1"}
	args := []any{viewerID}
	if query != "" {
		wheres = append(wheres, "l.title LIKE ?")
		args = append(args, "%"+query+"%")
	}
	orderBy := "ORDER BY l.updated_at DESC"
	if sort == "popular" {
		orderBy = "ORDER BY like_count DESC, l.updated_at DESC"
	}
	args = append(args, limit, offset)
	sqlQuery := listSelectCols + " WHERE " + strings.Join(wheres, " AND ") + " " + orderBy + " LIMIT ? OFFSET ?"

	rows, err := s.db.QueryContext(ctx, sqlQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("browsing public lists: %w", err)
	}
	defer rows.Close()

	lists, err := collectLists(rows)
	if err != nil {
		return nil, err
	}
	if err := s.attachPreviewPosters(ctx, lists); err != nil {
		return nil, err
	}
	return lists, nil
}

// ListByUser returns lists owned by ownerUserID, optionally including private lists.
func (s *ListStore) ListByUser(ctx context.Context, ownerUserID int64, includePrivate bool, viewerID int64, limit, offset int) ([]domain.UserList, error) {
	wheres := []string{"l.user_id = ?"}
	if !includePrivate {
		wheres = append(wheres, "l.is_public = 1")
	}
	sqlQuery := listSelectCols + " WHERE " + strings.Join(wheres, " AND ") + " ORDER BY l.updated_at DESC LIMIT ? OFFSET ?"

	rows, err := s.db.QueryContext(ctx, sqlQuery, viewerID, ownerUserID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("listing user lists: %w", err)
	}
	defer rows.Close()

	lists, err := collectLists(rows)
	if err != nil {
		return nil, err
	}
	if err := s.attachPreviewPosters(ctx, lists); err != nil {
		return nil, err
	}
	return lists, nil
}

// PopularLists returns public non-empty lists ordered by like count and recency.
func (s *ListStore) PopularLists(ctx context.Context, viewerID int64, limit int) ([]domain.UserList, error) {
	sqlQuery := listSelectCols + `
		WHERE l.is_public = 1
		  AND EXISTS (SELECT 1 FROM user_list_items li_any WHERE li_any.list_id = l.id)
		ORDER BY like_count DESC, l.updated_at DESC
		LIMIT ?`

	rows, err := s.db.QueryContext(ctx, sqlQuery, viewerID, limit)
	if err != nil {
		return nil, fmt.Errorf("loading popular lists: %w", err)
	}
	defer rows.Close()

	lists, err := collectLists(rows)
	if err != nil {
		return nil, err
	}
	if err := s.attachPreviewPosters(ctx, lists); err != nil {
		return nil, err
	}
	return lists, nil
}

// AddItem inserts an item at the next position (or updates note on duplicate) and bumps user_lists.updated_at.
func (s *ListStore) AddItem(ctx context.Context, item domain.ListItem) (domain.ListItem, error) {
	var nextPos int
	if err := s.db.QueryRowContext(ctx, `SELECT COALESCE(MAX(position), -1) + 1 FROM user_list_items WHERE list_id = ?`, item.ListID).Scan(&nextPos); err != nil {
		return domain.ListItem{}, fmt.Errorf("computing next list position: %w", err)
	}

	const insertQuery = `
		INSERT INTO user_list_items
			(list_id, media_type, media_slug, title, poster_url, release_year, position, note)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			title = VALUES(title),
			poster_url = VALUES(poster_url),
			release_year = VALUES(release_year),
			note = VALUES(note)`

	if _, err := s.db.ExecContext(ctx, insertQuery,
		item.ListID, item.MediaType, item.MediaSlug,
		item.Title, item.PosterURL, item.ReleaseYear,
		nextPos, item.Note,
	); err != nil {
		return domain.ListItem{}, fmt.Errorf("adding list item: %w", err)
	}

	if _, err := s.db.ExecContext(ctx, `UPDATE user_lists SET updated_at = CURRENT_TIMESTAMP WHERE id = ?`, item.ListID); err != nil {
		return domain.ListItem{}, fmt.Errorf("bumping list updated_at: %w", err)
	}

	const selectQuery = `
		SELECT id, list_id, media_type, media_slug, title, COALESCE(poster_url, ''),
		       release_year, position, COALESCE(note, ''), added_at
		FROM user_list_items
		WHERE list_id = ? AND media_type = ? AND media_slug = ?`

	var saved domain.ListItem
	if err := s.db.QueryRowContext(ctx, selectQuery, item.ListID, item.MediaType, item.MediaSlug).Scan(
		&saved.ID, &saved.ListID, &saved.MediaType, &saved.MediaSlug,
		&saved.Title, &saved.PosterURL, &saved.ReleaseYear,
		&saved.Position, &saved.Note, &saved.AddedAt,
	); err != nil {
		return domain.ListItem{}, fmt.Errorf("loading saved list item: %w", err)
	}
	return saved, nil
}

// RemoveItem deletes an item from a list and bumps updated_at.
func (s *ListStore) RemoveItem(ctx context.Context, listID int64, mediaType, mediaSlug string) error {
	if _, err := s.db.ExecContext(ctx,
		`DELETE FROM user_list_items WHERE list_id = ? AND media_type = ? AND media_slug = ?`,
		listID, mediaType, mediaSlug,
	); err != nil {
		return fmt.Errorf("removing list item: %w", err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE user_lists SET updated_at = CURRENT_TIMESTAMP WHERE id = ?`, listID); err != nil {
		return fmt.Errorf("bumping list updated_at: %w", err)
	}
	return nil
}

// ReorderItems updates positions 0..N-1 inside a SQL transaction and bumps updated_at.
func (s *ListStore) ReorderItems(ctx context.Context, listID int64, items []domain.ListItemKey) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("starting reorder tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	const updatePos = `
		UPDATE user_list_items
		SET position = ?
		WHERE list_id = ? AND media_type = ? AND media_slug = ?`

	for i, it := range items {
		if _, err := tx.ExecContext(ctx, updatePos, i, listID, it.MediaType, it.MediaSlug); err != nil {
			return fmt.Errorf("updating item position %d: %w", i, err)
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE user_lists SET updated_at = CURRENT_TIMESTAMP WHERE id = ?`, listID); err != nil {
		return fmt.Errorf("bumping list updated_at: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing reorder tx: %w", err)
	}
	return nil
}

// SetListLike likes or unlikes a list and returns the updated like count.
func (s *ListStore) SetListLike(ctx context.Context, userID, listID int64, liked bool) (int, error) {
	if liked {
		if _, err := s.db.ExecContext(ctx, `INSERT IGNORE INTO list_likes (user_id, list_id) VALUES (?, ?)`, userID, listID); err != nil {
			return 0, fmt.Errorf("liking list: %w", err)
		}
	} else {
		if _, err := s.db.ExecContext(ctx, `DELETE FROM list_likes WHERE user_id = ? AND list_id = ?`, userID, listID); err != nil {
			return 0, fmt.Errorf("unliking list: %w", err)
		}
	}

	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM list_likes WHERE list_id = ?`, listID).Scan(&count); err != nil {
		return 0, fmt.Errorf("counting list likes: %w", err)
	}
	return count, nil
}

func collectLists(rows *sql.Rows) ([]domain.UserList, error) {
	lists := make([]domain.UserList, 0)
	for rows.Next() {
		var l domain.UserList
		if err := rows.Scan(
			&l.ID, &l.UserID, &l.Title, &l.Description, &l.IsPublic, &l.IsRanked,
			&l.CreatedAt, &l.UpdatedAt, &l.Author.Username, &l.Author.DisplayName,
			&l.ItemCount, &l.LikeCount, &l.LikedByMe,
		); err != nil {
			return nil, fmt.Errorf("scanning list: %w", err)
		}
		l.PosterURLs = []string{}
		lists = append(lists, l)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating lists: %w", err)
	}
	return lists, nil
}

// attachPreviewPosters batch-loads up to 4 poster URLs per list in a single query (no N+1).
func (s *ListStore) attachPreviewPosters(ctx context.Context, lists []domain.UserList) error {
	if len(lists) == 0 {
		return nil
	}

	placeholders := strings.Repeat("?,", len(lists))
	placeholders = placeholders[:len(placeholders)-1]
	args := make([]any, len(lists))
	for i, l := range lists {
		args[i] = l.ID
	}

	query := fmt.Sprintf(`
		SELECT list_id, COALESCE(poster_url, '')
		FROM user_list_items
		WHERE list_id IN (%s) AND poster_url IS NOT NULL AND poster_url <> ''
		ORDER BY list_id ASC, position ASC, added_at ASC`, placeholders)

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("loading list preview posters: %w", err)
	}
	defer rows.Close()

	postersByList := make(map[int64][]string, len(lists))
	for rows.Next() {
		var listID int64
		var posterURL string
		if err := rows.Scan(&listID, &posterURL); err != nil {
			return fmt.Errorf("scanning preview poster: %w", err)
		}
		if len(postersByList[listID]) < 4 {
			postersByList[listID] = append(postersByList[listID], posterURL)
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterating preview posters: %w", err)
	}

	for i := range lists {
		if urls, ok := postersByList[lists[i].ID]; ok {
			lists[i].PosterURLs = urls
		} else {
			lists[i].PosterURLs = []string{}
		}
	}
	return nil
}
