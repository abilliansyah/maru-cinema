package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/abilliansyah/film-api/internal/domain"
)

// ErrInvalidList indicates a list field (title, description, note) failed validation.
var ErrInvalidList = errors.New("invalid list")

// ListRepository persists custom user lists, list items, and list likes.
type ListRepository interface {
	Create(ctx context.Context, list domain.UserList) (domain.UserList, error)
	Update(ctx context.Context, list domain.UserList) (domain.UserList, error)
	Delete(ctx context.Context, listID int64) error
	GetByID(ctx context.Context, listID int64, viewerID int64) (domain.UserList, error)
	ListItems(ctx context.Context, listID int64, ownerUserID int64) ([]domain.ListItem, error)
	BrowsePublic(ctx context.Context, sort, query string, viewerID int64, limit, offset int) ([]domain.UserList, error)
	ListByUser(ctx context.Context, ownerUserID int64, includePrivate bool, viewerID int64, limit, offset int) ([]domain.UserList, error)
	PopularLists(ctx context.Context, viewerID int64, limit int) ([]domain.UserList, error)
	AddItem(ctx context.Context, item domain.ListItem) (domain.ListItem, error)
	RemoveItem(ctx context.Context, listID int64, mediaType, mediaSlug string) error
	ReorderItems(ctx context.Context, listID int64, items []domain.ListItemKey) error
	SetListLike(ctx context.Context, userID, listID int64, liked bool) (int, error)
}

// ListInput carries fields for creating a custom list.
type ListInput struct {
	Title       string
	Description string
	IsPublic    bool
	IsRanked    bool
}

// ListPatchInput carries optional fields for updating a custom list.
type ListPatchInput struct {
	Title       *string
	Description *string
	IsPublic    *bool
	IsRanked    *bool
}

// ListService manages custom user lists, items, reordering, privacy, and likes.
type ListService struct {
	lists  ListRepository
	films  FilmRepository
	series SeriesRepository
	users  UserLookup
}

// NewListService constructs a ListService.
func NewListService(lists ListRepository, films FilmRepository, series SeriesRepository, users UserLookup) *ListService {
	return &ListService{
		lists:  lists,
		films:  films,
		series: series,
		users:  users,
	}
}

func validateListFields(title, description string) (string, string, error) {
	title = strings.TrimSpace(title)
	description = strings.TrimSpace(description)
	titleLen := len([]rune(title))
	if titleLen < 1 || titleLen > 120 {
		return "", "", fmt.Errorf("%w: title must be between 1 and 120 characters", ErrInvalidList)
	}
	if len([]rune(description)) > 2000 {
		return "", "", fmt.Errorf("%w: description must be at most 2000 characters", ErrInvalidList)
	}
	return title, description, nil
}

// Create validates and creates a new custom list for userID.
func (s *ListService) Create(ctx context.Context, userID int64, input ListInput) (domain.UserList, error) {
	title, desc, err := validateListFields(input.Title, input.Description)
	if err != nil {
		return domain.UserList{}, err
	}
	created, err := s.lists.Create(ctx, domain.UserList{
		UserID:      userID,
		Title:       title,
		Description: desc,
		IsPublic:    input.IsPublic,
		IsRanked:    input.IsRanked,
	})
	if err != nil {
		return domain.UserList{}, err
	}
	if created.PosterURLs == nil {
		created.PosterURLs = []string{}
	}
	return created, nil
}

// Update verifies ownership, validates fields, and updates list metadata.
func (s *ListService) Update(ctx context.Context, userID, listID int64, input ListPatchInput) (domain.UserList, error) {
	existing, err := s.lists.GetByID(ctx, listID, userID)
	if err != nil {
		return domain.UserList{}, err
	}
	if existing.UserID != userID {
		return domain.UserList{}, domain.ErrForbidden
	}

	if input.Title != nil {
		existing.Title = *input.Title
	}
	if input.Description != nil {
		existing.Description = *input.Description
	}
	if input.IsPublic != nil {
		existing.IsPublic = *input.IsPublic
	}
	if input.IsRanked != nil {
		existing.IsRanked = *input.IsRanked
	}

	title, desc, err := validateListFields(existing.Title, existing.Description)
	if err != nil {
		return domain.UserList{}, err
	}
	existing.Title = title
	existing.Description = desc

	updated, err := s.lists.Update(ctx, existing)
	if err != nil {
		return domain.UserList{}, err
	}
	if updated.PosterURLs == nil {
		updated.PosterURLs = []string{}
	}
	return updated, nil
}

// Delete verifies ownership and deletes the list.
func (s *ListService) Delete(ctx context.Context, userID, listID int64) error {
	existing, err := s.lists.GetByID(ctx, listID, userID)
	if err != nil {
		return err
	}
	if existing.UserID != userID {
		return domain.ErrForbidden
	}
	return s.lists.Delete(ctx, listID)
}

// GetDetail returns list metadata and ordered items.
// Private lists return ErrListNotFound to non-owners to avoid leaking existence.
func (s *ListService) GetDetail(ctx context.Context, listID, viewerID int64) (domain.ListDetail, error) {
	list, err := s.lists.GetByID(ctx, listID, viewerID)
	if err != nil {
		return domain.ListDetail{}, err
	}
	if !list.IsPublic && list.UserID != viewerID {
		return domain.ListDetail{}, domain.ErrListNotFound
	}
	if list.PosterURLs == nil {
		list.PosterURLs = []string{}
	}
	items, err := s.lists.ListItems(ctx, list.ID, list.UserID)
	if err != nil {
		return domain.ListDetail{}, err
	}
	if items == nil {
		items = []domain.ListItem{}
	}
	return domain.ListDetail{
		UserList: list,
		Items:    items,
	}, nil
}

// BrowsePublic returns public lists filtered by optional query and sorted by popularity or recency.
func (s *ListService) BrowsePublic(ctx context.Context, sort, query string, viewerID int64, limit, offset int) ([]domain.UserList, error) {
	if sort != "popular" {
		sort = "recent"
	}
	query = strings.TrimSpace(query)
	limit = clampLogLimit(limit, 20, 50)
	if offset < 0 {
		offset = 0
	}
	lists, err := s.lists.BrowsePublic(ctx, sort, query, viewerID, limit, offset)
	if err != nil {
		return nil, err
	}
	return normalizeListSlice(lists), nil
}

// ListByUsername returns lists owned by username, including private lists only when viewer is the owner.
func (s *ListService) ListByUsername(ctx context.Context, username string, viewerID int64, limit, offset int) ([]domain.UserList, error) {
	owner, err := s.users.ByUsername(ctx, domain.NormalizeUsername(username))
	if err != nil {
		return nil, err
	}
	includePrivate := viewerID > 0 && viewerID == owner.ID
	limit = clampLogLimit(limit, 20, 50)
	if offset < 0 {
		offset = 0
	}
	lists, err := s.lists.ListByUser(ctx, owner.ID, includePrivate, viewerID, limit, offset)
	if err != nil {
		return nil, err
	}
	return normalizeListSlice(lists), nil
}

// ListMine returns all lists (public and private) owned by userID.
func (s *ListService) ListMine(ctx context.Context, userID int64, limit, offset int) ([]domain.UserList, error) {
	limit = clampLogLimit(limit, 50, 100)
	if offset < 0 {
		offset = 0
	}
	lists, err := s.lists.ListByUser(ctx, userID, true, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	return normalizeListSlice(lists), nil
}

// PopularLists returns public non-empty lists ordered by like count and recency.
func (s *ListService) PopularLists(ctx context.Context, viewerID int64, limit int) ([]domain.UserList, error) {
	limit = clampLogLimit(limit, 6, 50)
	lists, err := s.lists.PopularLists(ctx, viewerID, limit)
	if err != nil {
		return nil, err
	}
	return normalizeListSlice(lists), nil
}

// AddItem verifies ownership, validates media and note, resolves catalog snapshot, and adds the item to the list.
func (s *ListService) AddItem(ctx context.Context, userID, listID int64, mediaType, mediaSlug, note string) (domain.ListItem, error) {
	if err := domain.ValidateMediaType(mediaType); err != nil {
		return domain.ListItem{}, err
	}
	mediaSlug = strings.TrimSpace(mediaSlug)
	if mediaSlug == "" {
		return domain.ListItem{}, domain.ErrMediaNotFound
	}
	note = strings.TrimSpace(note)
	if len([]rune(note)) > 500 {
		return domain.ListItem{}, fmt.Errorf("%w: note must be at most 500 characters", ErrInvalidList)
	}

	existing, err := s.lists.GetByID(ctx, listID, userID)
	if err != nil {
		return domain.ListItem{}, err
	}
	if existing.UserID != userID {
		return domain.ListItem{}, domain.ErrForbidden
	}

	title, posterURL, releaseYear, err := s.resolveMediaSnapshot(ctx, mediaType, mediaSlug)
	if err != nil {
		return domain.ListItem{}, err
	}

	return s.lists.AddItem(ctx, domain.ListItem{
		ListID:      listID,
		MediaType:   mediaType,
		MediaSlug:   mediaSlug,
		Title:       title,
		PosterURL:   posterURL,
		ReleaseYear: releaseYear,
		Note:        note,
	})
}

// RemoveItem verifies ownership and removes an item from the list.
func (s *ListService) RemoveItem(ctx context.Context, userID, listID int64, mediaType, mediaSlug string) error {
	if err := domain.ValidateMediaType(mediaType); err != nil {
		return err
	}
	existing, err := s.lists.GetByID(ctx, listID, userID)
	if err != nil {
		return err
	}
	if existing.UserID != userID {
		return domain.ErrForbidden
	}
	return s.lists.RemoveItem(ctx, listID, mediaType, strings.TrimSpace(mediaSlug))
}

// ReorderItems verifies ownership, validates item keys, and updates item positions.
func (s *ListService) ReorderItems(ctx context.Context, userID, listID int64, items []domain.ListItemKey) error {
	existing, err := s.lists.GetByID(ctx, listID, userID)
	if err != nil {
		return err
	}
	if existing.UserID != userID {
		return domain.ErrForbidden
	}
	cleaned := make([]domain.ListItemKey, 0, len(items))
	for _, it := range items {
		if err := domain.ValidateMediaType(it.MediaType); err != nil {
			return err
		}
		slug := strings.TrimSpace(it.MediaSlug)
		if slug == "" {
			return domain.ErrMediaNotFound
		}
		cleaned = append(cleaned, domain.ListItemKey{
			MediaType: it.MediaType,
			MediaSlug: slug,
		})
	}
	return s.lists.ReorderItems(ctx, listID, cleaned)
}

// ToggleLike likes or unlikes a public list. Private lists return ErrListNotFound.
func (s *ListService) ToggleLike(ctx context.Context, userID, listID int64, liked bool) (int, error) {
	existing, err := s.lists.GetByID(ctx, listID, userID)
	if err != nil {
		return 0, err
	}
	if !existing.IsPublic {
		return 0, domain.ErrListNotFound
	}
	return s.lists.SetListLike(ctx, userID, listID, liked)
}

func (s *ListService) resolveMediaSnapshot(ctx context.Context, mediaType, mediaSlug string) (title, posterURL string, releaseYear int, err error) {
	switch mediaType {
	case "film":
		film, err := s.films.BySlug(ctx, mediaSlug)
		if errors.Is(err, domain.ErrFilmNotFound) {
			return "", "", 0, domain.ErrMediaNotFound
		}
		if err != nil {
			return "", "", 0, err
		}
		return film.Title, film.PosterURL, film.ReleaseYear, nil
	case "series":
		ser, err := s.series.BySlug(ctx, mediaSlug)
		if errors.Is(err, domain.ErrSeriesNotFound) {
			return "", "", 0, domain.ErrMediaNotFound
		}
		if err != nil {
			return "", "", 0, err
		}
		return ser.Title, ser.PosterPath, ser.FirstAirYear, nil
	default:
		return "", "", 0, domain.ErrInvalidMediaType
	}
}

func normalizeListSlice(lists []domain.UserList) []domain.UserList {
	if lists == nil {
		return []domain.UserList{}
	}
	for i := range lists {
		if lists[i].PosterURLs == nil {
			lists[i].PosterURLs = []string{}
		}
	}
	return lists
}
