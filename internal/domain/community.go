package domain

import (
	"errors"
	"math"
	"regexp"
	"strings"
	"time"
)

var (
	// ErrUsernameTaken is returned when a username is already registered to another user.
	ErrUsernameTaken = errors.New("username already taken")
	// ErrInvalidUsername is returned when a username does not match ^[a-z0-9_]{3,30}$.
	ErrInvalidUsername = errors.New("username must be 3-30 lowercase letters, digits, or underscores")
	// ErrInvalidRating is returned when a rating is outside 0.5..5.0 or not a 0.5 multiple.
	ErrInvalidRating = errors.New("rating must be between 0.5 and 5.0 in 0.5 increments")
	// ErrCannotUnwatchRated is returned when unwatching a title that still has a rating or review.
	ErrCannotUnwatchRated = errors.New("cannot unwatch while rating or review exists; delete log instead")
	// ErrListNotFound is returned when a custom list does not exist or is not accessible.
	ErrListNotFound = errors.New("list not found")
	// ErrForbidden is returned when a user attempts an action on a resource they do not own.
	ErrForbidden = errors.New("forbidden")
	// ErrMediaNotFound is returned when a referenced film or series slug does not exist.
	ErrMediaNotFound = errors.New("media not found")
	// ErrInvalidMediaType is returned when media_type is not "film" or "series".
	ErrInvalidMediaType = errors.New("media_type must be film or series")
)

var (
	usernamePattern      = regexp.MustCompile(`^[a-z0-9_]{3,30}$`)
	nonUsernameCharRegex = regexp.MustCompile(`[^a-z0-9_]+`)
	multiUnderscoreRegex = regexp.MustCompile(`_+`)
)

const maxUsernameBaseLen = 24

// NormalizeUsername lowercases and trims surrounding whitespace from a username.
func NormalizeUsername(u string) string {
	return strings.ToLower(strings.TrimSpace(u))
}

// ValidateUsername checks that u strictly matches ^[a-z0-9_]{3,30}$.
func ValidateUsername(u string) error {
	if !usernamePattern.MatchString(u) {
		return ErrInvalidUsername
	}
	return nil
}

// GenerateUsernameBase derives a clean username prefix (max 24 chars, >= 3 chars)
// from displayName, falling back to the email local part, and finally "user".
func GenerateUsernameBase(displayName, email string) string {
	if candidate := sanitizeUsernameCandidate(displayName); len(candidate) >= 3 {
		return candidate
	}
	localPart := email
	if at := strings.IndexByte(email, '@'); at >= 0 {
		localPart = email[:at]
	}
	if candidate := sanitizeUsernameCandidate(localPart); len(candidate) >= 3 {
		return candidate
	}
	return "user"
}

func sanitizeUsernameCandidate(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = nonUsernameCharRegex.ReplaceAllString(s, "_")
	s = multiUnderscoreRegex.ReplaceAllString(s, "_")
	s = strings.Trim(s, "_")
	if len(s) > maxUsernameBaseLen {
		s = strings.TrimRight(s[:maxUsernameBaseLen], "_")
	}
	return s
}

// ValidateMediaType ensures mediaType is either "film" or "series".
func ValidateMediaType(t string) error {
	if t != "film" && t != "series" {
		return ErrInvalidMediaType
	}
	return nil
}

// RatingToHalfSteps converts a decimal star rating (0.5..5.0 in 0.5 increments)
// into integer half-steps (1..10). A nil pointer maps to (nil, nil).
func RatingToHalfSteps(r *float64) (*uint8, error) {
	if r == nil {
		return nil, nil
	}
	v := *r
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return nil, ErrInvalidRating
	}
	if v < 0.5-1e-9 || v > 5.0+1e-9 {
		return nil, ErrInvalidRating
	}
	scaled := v * 2.0
	rounded := math.Round(scaled)
	if math.Abs(scaled-rounded) > 1e-9 {
		return nil, ErrInvalidRating
	}
	step := int(rounded)
	if step < 1 || step > 10 {
		return nil, ErrInvalidRating
	}
	out := uint8(step)
	return &out, nil
}

// HalfStepsToRating converts integer half-steps (1..10) back into decimal stars (0.5..5.0).
func HalfStepsToRating(s *uint8) *float64 {
	if s == nil {
		return nil
	}
	v := float64(*s) / 2.0
	return &v
}

// MediaLog represents a user's watched/liked/rated/reviewed record for a film or series.
type MediaLog struct {
	ID              int64      `json:"id"`
	UserID          int64      `json:"user_id"`
	MediaType       string     `json:"media_type"`
	MediaSlug       string     `json:"media_slug"`
	Title           string     `json:"title"`
	PosterURL       string     `json:"poster_url"`
	ReleaseYear     int        `json:"release_year"`
	Watched         bool       `json:"watched"`
	Liked           bool       `json:"liked"`
	Rating          *float64   `json:"rating"`
	ReviewText      string     `json:"review_text"`
	ContainsSpoiler bool       `json:"contains_spoiler"`
	WatchedAt       *time.Time `json:"watched_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// RatingBucket holds the count of logs at a specific half-star rating (0.5..5.0).
type RatingBucket struct {
	Rating float64 `json:"rating"`
	Count  int     `json:"count"`
}

// MediaCommunityStats aggregates community activity and viewer log for a media item.
type MediaCommunityStats struct {
	MediaType       string         `json:"media_type"`
	MediaSlug       string         `json:"media_slug"`
	WatchedCount    int            `json:"watched_count"`
	LikedCount      int            `json:"liked_count"`
	RatingCount     int            `json:"rating_count"`
	AverageRating   float64        `json:"average_rating"`
	RatingHistogram []RatingBucket `json:"rating_histogram"`
	MyLog           *MediaLog      `json:"my_log"`
}

// ReviewAuthor is the public identity shown on reviews and custom lists.
type ReviewAuthor struct {
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
}

// ReviewItem is a public log/review entry enriched with author info and like metadata.
type ReviewItem struct {
	ID              int64        `json:"id"`
	MediaType       string       `json:"media_type"`
	MediaSlug       string       `json:"media_slug"`
	Title           string       `json:"title"`
	PosterURL       string       `json:"poster_url"`
	ReleaseYear     int          `json:"release_year"`
	Watched         bool         `json:"watched"`
	Liked           bool         `json:"liked"`
	Rating          *float64     `json:"rating"`
	ReviewText      string       `json:"review_text"`
	ContainsSpoiler bool         `json:"contains_spoiler"`
	WatchedAt       *time.Time   `json:"watched_at"`
	CreatedAt       time.Time    `json:"created_at"`
	UpdatedAt       time.Time    `json:"updated_at"`
	Author          ReviewAuthor `json:"author"`
	LikeCount       int          `json:"like_count"`
	LikedByMe       bool         `json:"liked_by_me"`
}

// MostLikedItem represents a title in the homepage "Paling Banyak Disukai" feed.
type MostLikedItem struct {
	MediaType     string  `json:"media_type"`
	MediaSlug     string  `json:"media_slug"`
	Title         string  `json:"title"`
	PosterURL     string  `json:"poster_url"`
	ReleaseYear   int     `json:"release_year"`
	LikedCount    int     `json:"liked_count"`
	WatchedCount  int     `json:"watched_count"`
	AverageRating float64 `json:"average_rating"`
	CatalogRating float64 `json:"catalog_rating"`
	Source        string  `json:"source"`
}

// UserList is a user-curated custom list of films and/or series.
type UserList struct {
	ID          int64        `json:"id"`
	UserID      int64        `json:"user_id"`
	Title       string       `json:"title"`
	Description string       `json:"description"`
	IsPublic    bool         `json:"is_public"`
	IsRanked    bool         `json:"is_ranked"`
	ItemCount   int          `json:"item_count"`
	LikeCount   int          `json:"like_count"`
	LikedByMe   bool         `json:"liked_by_me"`
	PosterURLs  []string     `json:"poster_urls"`
	Author      ReviewAuthor `json:"author"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

// ListItem is a single media entry within a custom list.
type ListItem struct {
	ID          int64     `json:"id"`
	ListID      int64     `json:"list_id"`
	MediaType   string    `json:"media_type"`
	MediaSlug   string    `json:"media_slug"`
	Title       string    `json:"title"`
	PosterURL   string    `json:"poster_url"`
	ReleaseYear int       `json:"release_year"`
	Position    int       `json:"position"`
	Note        string    `json:"note"`
	OwnerRating *float64  `json:"owner_rating"`
	OwnerLiked  bool      `json:"owner_liked"`
	AddedAt     time.Time `json:"added_at"`
}

// ListItemKey identifies a media entry within a custom list for reordering.
type ListItemKey struct {
	MediaType string `json:"media_type"`
	MediaSlug string `json:"media_slug"`
}

// ListDetail extends UserList with its ordered items.
type ListDetail struct {
	UserList
	Items []ListItem `json:"items"`
}

// ProfileStats aggregates a user's public community activity.
type ProfileStats struct {
	WatchedCount    int            `json:"watched_count"`
	LikedCount      int            `json:"liked_count"`
	ReviewCount     int            `json:"review_count"`
	ListCount       int            `json:"list_count"`
	AverageRating   float64        `json:"average_rating"`
	RatingHistogram []RatingBucket `json:"rating_histogram"`
}

// FavoriteInput is the client payload for setting a user's Top 4 favorite slots.
type FavoriteInput struct {
	MediaType string `json:"media_type"`
	MediaSlug string `json:"media_slug"`
}

// FavoriteItem represents one slot (1..4) in a user's Top 4 favorites showcase.
type FavoriteItem struct {
	Position    int    `json:"position"`
	MediaType   string `json:"media_type"`
	MediaSlug   string `json:"media_slug"`
	Title       string `json:"title"`
	PosterURL   string `json:"poster_url"`
	ReleaseYear int    `json:"release_year"`
}

// UserProfile is the public representation of a user profile (never exposes email).
type UserProfile struct {
	Username    string         `json:"username"`
	DisplayName string         `json:"display_name"`
	Bio         string         `json:"bio"`
	CreatedAt   time.Time      `json:"created_at"`
	Stats       ProfileStats   `json:"stats"`
	Favorites   []FavoriteItem `json:"favorites"`
}

// DiaryEntry represents a single chronological watch log entry in a user's diary.
type DiaryEntry struct {
	ID              int64    `json:"id"`
	MediaType       string   `json:"media_type"`
	MediaSlug       string   `json:"media_slug"`
	Title           string   `json:"title"`
	PosterURL       string   `json:"poster_url"`
	ReleaseYear     int      `json:"release_year"`
	WatchedDate     string   `json:"watched_date"`
	Rating          *float64 `json:"rating"`
	Liked           bool     `json:"liked"`
	HasReview       bool     `json:"has_review"`
	ContainsSpoiler bool     `json:"contains_spoiler"`
	ReviewText      string   `json:"review_text"`
}

// DiaryResponse holds a user's diary entries and available filter years.
type DiaryResponse struct {
	Year           int          `json:"year"`
	AvailableYears []int        `json:"available_years"`
	Entries        []DiaryEntry `json:"entries"`
}

// GenreStat holds watch count and average rating for one genre.
type GenreStat struct {
	Slug          string  `json:"slug"`
	Name          string  `json:"name"`
	Count         int     `json:"count"`
	AverageRating float64 `json:"average_rating"`
}

// DecadeStat holds watch count for a release decade bucket.
type DecadeStat struct {
	Decade int    `json:"decade"`
	Label  string `json:"label"`
	Count  int    `json:"count"`
}

// MonthlyStat holds watch count for a calendar month (1..12).
type MonthlyStat struct {
	Month int `json:"month"`
	Count int `json:"count"`
}

// DetailedProfileStats holds deep watch statistics for a user's profile.
type DetailedProfileStats struct {
	Year             int           `json:"year"`
	ActivityYear     int           `json:"activity_year"`
	AvailableYears   []int         `json:"available_years"`
	TotalWatched     int           `json:"total_watched"`
	FilmCount        int           `json:"film_count"`
	SeriesCount      int           `json:"series_count"`
	TotalFilmMinutes int           `json:"total_film_minutes"`
	AverageRating    float64       `json:"average_rating"`
	TopGenres        []GenreStat   `json:"top_genres"`
	Decades          []DecadeStat  `json:"decades"`
	MonthlyActivity  []MonthlyStat `json:"monthly_activity"`
}
