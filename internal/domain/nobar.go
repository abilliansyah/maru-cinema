package domain

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	// ErrNobarRoomNotFound is returned when a Nobar room code does not exist or has expired.
	ErrNobarRoomNotFound = errors.New("nobar room not found")
	// ErrNobarForbidden is returned when a non-host attempts a host-only playback control action.
	ErrNobarForbidden = errors.New("only host can control nobar playback")
	// ErrNobarInvalidInput is returned when a Nobar control action or chat message fails validation.
	ErrNobarInvalidInput = errors.New("invalid nobar input")
)

const (
	// NobarControlPlay resumes playback in a Nobar room.
	NobarControlPlay = "play"
	// NobarControlPause pauses playback in a Nobar room.
	NobarControlPause = "pause"
	// NobarControlSeek jumps playback to a specific timestamp in a Nobar room.
	NobarControlSeek = "seek"
	// NobarControlEpisode switches the active season and episode for a series Nobar room.
	NobarControlEpisode = "episode"

	// NobarEventSync carries updated room playback state.
	NobarEventSync = "sync"
	// NobarEventChat carries a newly posted chat message.
	NobarEventChat = "chat"
	// NobarEventPresence carries an updated list of online participants.
	NobarEventPresence = "presence"
	// NobarEventRoomClosed notifies subscribers that a room has been closed.
	NobarEventRoomClosed = "room_closed"

	// NobarMaxChatLength is the maximum permitted length in Unicode runes for a Nobar chat message.
	NobarMaxChatLength = 500
)

// NobarRoomState represents the synchronized playback state and metadata of a Nobar room.
type NobarRoomState struct {
	Code          string    `json:"code"`
	MediaType     string    `json:"media_type"`
	MediaSlug     string    `json:"media_slug"`
	Title         string    `json:"title"`
	PosterURL     string    `json:"poster_url"`
	SeasonNumber  int       `json:"season_number"`
	EpisodeNumber int       `json:"episode_number"`
	HostUserID    int64     `json:"host_user_id"`
	Playing       bool      `json:"playing"`
	PositionSec   float64   `json:"position_sec"`
	UpdatedAt     time.Time `json:"updated_at"`
	CreatedAt     time.Time `json:"created_at"`
}

// NobarParticipant represents a connected viewer in a Nobar room without exposing private account fields.
type NobarParticipant struct {
	UserID      int64  `json:"user_id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	IsHost      bool   `json:"is_host"`
}

// NobarChatMessage represents a single live chat message inside a Nobar room.
type NobarChatMessage struct {
	ID          string    `json:"id"`
	UserID      int64     `json:"user_id"`
	Username    string    `json:"username"`
	DisplayName string    `json:"display_name"`
	IsHost      bool      `json:"is_host"`
	Text        string    `json:"text"`
	SentAt      time.Time `json:"sent_at"`
}

// NobarEvent represents a real-time SSE payload broadcast to subscribers of a Nobar room.
type NobarEvent struct {
	Type         string             `json:"type"`
	State        *NobarRoomState    `json:"state,omitempty"`
	Participants []NobarParticipant `json:"participants,omitempty"`
	Message      *NobarChatMessage  `json:"message,omitempty"`
}

// NobarRoomSnapshot represents the full initial state returned when joining or fetching a Nobar room.
type NobarRoomSnapshot struct {
	State        NobarRoomState     `json:"state"`
	Participants []NobarParticipant `json:"participants"`
	Messages     []NobarChatMessage `json:"messages"`
}

// ValidateNobarControlAction verifies that a host playback control command and its parameters are valid.
func ValidateNobarControlAction(action string, positionSec float64, seasonNum, episodeNum int) error {
	switch action {
	case NobarControlPlay, NobarControlPause, NobarControlSeek, NobarControlEpisode:
	default:
		return fmt.Errorf("%w: unsupported action %q", ErrNobarInvalidInput, action)
	}

	if math.IsNaN(positionSec) || math.IsInf(positionSec, 0) || positionSec < 0 {
		return fmt.Errorf("%w: position_sec must be a finite number >= 0", ErrNobarInvalidInput)
	}

	if action == NobarControlEpisode && (seasonNum <= 0 || episodeNum <= 0) {
		return fmt.Errorf("%w: season_number and episode_number must be > 0 for episode action", ErrNobarInvalidInput)
	}

	return nil
}

// ValidateNobarChatText trims surrounding whitespace and verifies the message is non-empty and within NobarMaxChatLength runes.
func ValidateNobarChatText(text string) (string, error) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return "", fmt.Errorf("%w: chat message cannot be empty", ErrNobarInvalidInput)
	}
	if utf8.RuneCountInString(trimmed) > NobarMaxChatLength {
		return "", fmt.Errorf("%w: chat message exceeds %d characters", ErrNobarInvalidInput, NobarMaxChatLength)
	}
	return trimmed, nil
}
