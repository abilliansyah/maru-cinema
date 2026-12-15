package domain_test

import (
	"encoding/json"
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/abilliansyah/film-api/internal/domain"
)

func TestNobarValidateControlAction(t *testing.T) {
	tests := []struct {
		name        string
		action      string
		positionSec float64
		seasonNum   int
		episodeNum  int
		wantErr     error
	}{
		{"valid play at 0", domain.NobarControlPlay, 0, 0, 0, nil},
		{"valid pause at positive position", domain.NobarControlPause, 125.5, 0, 0, nil},
		{"valid seek", domain.NobarControlSeek, 42.25, 0, 0, nil},
		{"valid episode", domain.NobarControlEpisode, 0, 1, 2, nil},
		{"valid episode with non-zero position", domain.NobarControlEpisode, 15.0, 2, 10, nil},

		{"empty action rejected", "", 0, 0, 0, domain.ErrNobarInvalidInput},
		{"unknown action rejected", "stop", 0, 0, 0, domain.ErrNobarInvalidInput},
		{"uppercase action rejected", "PLAY", 0, 0, 0, domain.ErrNobarInvalidInput},

		{"negative position rejected", domain.NobarControlPlay, -0.1, 0, 0, domain.ErrNobarInvalidInput},
		{"negative large position rejected", domain.NobarControlSeek, -100, 0, 0, domain.ErrNobarInvalidInput},
		{"NaN position rejected", domain.NobarControlPlay, math.NaN(), 0, 0, domain.ErrNobarInvalidInput},
		{"positive Inf position rejected", domain.NobarControlSeek, math.Inf(1), 0, 0, domain.ErrNobarInvalidInput},
		{"negative Inf position rejected", domain.NobarControlPause, math.Inf(-1), 0, 0, domain.ErrNobarInvalidInput},

		{"episode with zero season rejected", domain.NobarControlEpisode, 0, 0, 1, domain.ErrNobarInvalidInput},
		{"episode with negative season rejected", domain.NobarControlEpisode, 0, -1, 1, domain.ErrNobarInvalidInput},
		{"episode with zero episode rejected", domain.NobarControlEpisode, 0, 1, 0, domain.ErrNobarInvalidInput},
		{"episode with negative episode rejected", domain.NobarControlEpisode, 0, 1, -2, domain.ErrNobarInvalidInput},
		{"episode with both zero rejected", domain.NobarControlEpisode, 0, 0, 0, domain.ErrNobarInvalidInput},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := domain.ValidateNobarControlAction(tt.action, tt.positionSec, tt.seasonNum, tt.episodeNum)
			if tt.wantErr == nil {
				if err != nil {
					t.Fatalf("ValidateNobarControlAction(%q, %v, %d, %d) = %v, want nil", tt.action, tt.positionSec, tt.seasonNum, tt.episodeNum, err)
				}
				return
			}
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("ValidateNobarControlAction(%q, %v, %d, %d) = %v, want errors.Is(_, %v)", tt.action, tt.positionSec, tt.seasonNum, tt.episodeNum, err, tt.wantErr)
			}
		})
	}
}

func TestNobarValidateChatText(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr error
	}{
		{"valid simple message", "Halo semua!", "Halo semua!", nil},
		{"trims leading and trailing whitespace", "  \t\nNobar seru banget! \n ", "Nobar seru banget!", nil},
		{"exactly 500 ASCII runes allowed", strings.Repeat("a", domain.NobarMaxChatLength), strings.Repeat("a", domain.NobarMaxChatLength), nil},
		{"exactly 500 multibyte runes allowed", strings.Repeat("🎬", domain.NobarMaxChatLength), strings.Repeat("🎬", domain.NobarMaxChatLength), nil},
		{"500 runes with surrounding whitespace allowed after trim", "  " + strings.Repeat("x", domain.NobarMaxChatLength) + "  ", strings.Repeat("x", domain.NobarMaxChatLength), nil},
		{"empty string rejected", "", "", domain.ErrNobarInvalidInput},
		{"whitespace-only string rejected", "   \t\r\n  ", "", domain.ErrNobarInvalidInput},
		{"501 ASCII runes rejected", strings.Repeat("a", domain.NobarMaxChatLength+1), "", domain.ErrNobarInvalidInput},
		{"501 multibyte runes rejected", strings.Repeat("é", domain.NobarMaxChatLength+1), "", domain.ErrNobarInvalidInput},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := domain.ValidateNobarChatText(tt.input)
			if tt.wantErr == nil {
				if err != nil {
					t.Fatalf("ValidateNobarChatText() unexpected error: %v", err)
				}
				if got != tt.want {
					t.Errorf("ValidateNobarChatText() = %q, want %q", got, tt.want)
				}
				return
			}
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("ValidateNobarChatText() error = %v, want errors.Is(_, %v)", err, tt.wantErr)
			}
			if got != "" {
				t.Errorf("ValidateNobarChatText() returned %q on error, want empty string", got)
			}
		})
	}
}

func TestNobarConstantsAndJSONContracts(t *testing.T) {
	if domain.NobarMaxChatLength != 500 {
		t.Fatalf("NobarMaxChatLength = %d, want 500", domain.NobarMaxChatLength)
	}
	if domain.ErrNobarRoomNotFound == nil || domain.ErrNobarForbidden == nil || domain.ErrNobarInvalidInput == nil {
		t.Fatal("sentinel errors must be non-nil")
	}

	now := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	ev := domain.NobarEvent{
		Type: domain.NobarEventPresence,
		Participants: []domain.NobarParticipant{
			{UserID: 7, Username: "budi_99", DisplayName: "Budi", IsHost: true},
		},
	}
	raw, err := json.Marshal(ev)
	if err != nil {
		t.Fatalf("json.Marshal(NobarEvent) error = %v", err)
	}
	s := string(raw)
	if strings.Contains(s, `"state"`) || strings.Contains(s, `"message"`) {
		t.Errorf("NobarEvent omitempty failed, got %s", s)
	}

	snap := domain.NobarRoomSnapshot{
		State: domain.NobarRoomState{
			Code:          "AB12CD",
			MediaType:     "series",
			MediaSlug:     "dark",
			Title:         "Dark",
			PosterURL:     "https://image.tmdb.org/t/p/w500/dark.jpg",
			SeasonNumber:  1,
			EpisodeNumber: 2,
			HostUserID:    7,
			Playing:       true,
			PositionSec:   45.5,
			UpdatedAt:     now,
			CreatedAt:     now,
		},
		Participants: ev.Participants,
		Messages: []domain.NobarChatMessage{
			{
				ID:          "msg-1",
				UserID:      7,
				Username:    "budi_99",
				DisplayName: "Budi",
				IsHost:      true,
				Text:        "Mulai!",
				SentAt:      now,
			},
		},
	}
	snapRaw, err := json.Marshal(snap)
	if err != nil {
		t.Fatalf("json.Marshal(NobarRoomSnapshot) error = %v", err)
	}
	if !strings.Contains(string(snapRaw), `"media_slug":"dark"`) {
		t.Errorf("expected media_slug json field in %s", string(snapRaw))
	}
}
