package service

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/abilliansyah/film-api/internal/domain"
)

const (
	nobarCodeAlphabet  = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	nobarCodeLength    = 6
	nobarMaxMessages   = 50
	nobarSubBufferSize = 32
)

// CreateNobarRoomInput specifies the media and initial episode for a new Nobar watch-party room.
type CreateNobarRoomInput struct {
	MediaType     string
	MediaSlug     string
	SeasonNumber  int
	EpisodeNumber int
}

// NobarControlInput specifies a host playback control command for a Nobar room.
type NobarControlInput struct {
	Action        string
	PositionSec   float64
	SeasonNumber  int
	EpisodeNumber int
}

type nobarPresenceEntry struct {
	participant domain.NobarParticipant
	connCount   int
	joinedSeq   uint64
}

type nobarRoom struct {
	state          domain.NobarRoomState
	subs           map[uint64]chan domain.NobarEvent
	presence       map[int64]*nobarPresenceEntry
	messages       []domain.NobarChatMessage
	lastActivityAt time.Time
	joinSeq        uint64
}

// NobarService manages in-memory Nobar watch-party rooms, presence, chat, and SSE event fan-out.
type NobarService struct {
	films  FilmRepository
	series SeriesRepository
	users  UserRepository
	clock  Clock

	mu        sync.RWMutex
	rooms     map[string]*nobarRoom
	nextSubID atomic.Uint64
	nextMsgID atomic.Uint64
}

// NewNobarService constructs an in-memory NobarService hub.
func NewNobarService(films FilmRepository, series SeriesRepository, users UserRepository, clock Clock) *NobarService {
	return &NobarService{
		films:  films,
		series: series,
		users:  users,
		clock:  clock,
		rooms:  make(map[string]*nobarRoom),
	}
}

// CreateRoom validates the target media, resolves metadata and host user, and creates a new Nobar room.
func (s *NobarService) CreateRoom(ctx context.Context, hostUserID int64, in CreateNobarRoomInput) (domain.NobarRoomSnapshot, error) {
	mediaType := strings.TrimSpace(in.MediaType)
	mediaSlug := strings.TrimSpace(in.MediaSlug)
	if mediaSlug == "" {
		return domain.NobarRoomSnapshot{}, fmt.Errorf("%w: media_slug is required", domain.ErrNobarInvalidInput)
	}

	var title, posterURL string
	var seasonNum, episodeNum int

	switch mediaType {
	case "film":
		film, err := s.films.BySlug(ctx, mediaSlug)
		if err != nil {
			return domain.NobarRoomSnapshot{}, err
		}
		title = film.Title
		posterURL = film.PosterURL
	case "series":
		ser, err := s.series.BySlug(ctx, mediaSlug)
		if err != nil {
			return domain.NobarRoomSnapshot{}, err
		}
		title = ser.Title
		posterURL = ser.PosterPath
		seasonNum = in.SeasonNumber
		if seasonNum <= 0 {
			seasonNum = 1
		}
		episodeNum = in.EpisodeNumber
		if episodeNum <= 0 {
			episodeNum = 1
		}
	default:
		return domain.NobarRoomSnapshot{}, fmt.Errorf("%w: media_type must be film or series", domain.ErrNobarInvalidInput)
	}

	host, err := s.users.ByID(ctx, hostUserID)
	if err != nil {
		return domain.NobarRoomSnapshot{}, err
	}

	now := s.clock.Now()
	hostParticipant := domain.NobarParticipant{
		UserID:      host.ID,
		Username:    host.Username,
		DisplayName: host.DisplayName,
		IsHost:      true,
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	code, err := s.generateUniqueCodeLocked()
	if err != nil {
		return domain.NobarRoomSnapshot{}, err
	}

	room := &nobarRoom{
		state: domain.NobarRoomState{
			Code:          code,
			MediaType:     mediaType,
			MediaSlug:     mediaSlug,
			Title:         title,
			PosterURL:     posterURL,
			SeasonNumber:  seasonNum,
			EpisodeNumber: episodeNum,
			HostUserID:    host.ID,
			Playing:       false,
			PositionSec:   0,
			UpdatedAt:     now,
			CreatedAt:     now,
		},
		subs:           make(map[uint64]chan domain.NobarEvent),
		presence:       make(map[int64]*nobarPresenceEntry),
		lastActivityAt: now,
	}
	s.rooms[code] = room

	return domain.NobarRoomSnapshot{
		State:        room.state,
		Participants: []domain.NobarParticipant{hostParticipant},
		Messages:     []domain.NobarChatMessage{},
	}, nil
}

// GetRoom returns the current state, online participants, and recent chat messages for a room.
func (s *NobarService) GetRoom(_ context.Context, code string) (domain.NobarRoomSnapshot, error) {
	normCode := normalizeNobarCode(code)

	s.mu.RLock()
	defer s.mu.RUnlock()

	room, ok := s.rooms[normCode]
	if !ok {
		return domain.NobarRoomSnapshot{}, domain.ErrNobarRoomNotFound
	}

	return room.snapshot(), nil
}

// ControlRoom applies a host-only playback control action and broadcasts a sync event.
func (s *NobarService) ControlRoom(_ context.Context, userID int64, code string, in NobarControlInput) (domain.NobarRoomState, error) {
	if err := domain.ValidateNobarControlAction(in.Action, in.PositionSec, in.SeasonNumber, in.EpisodeNumber); err != nil {
		return domain.NobarRoomState{}, err
	}

	normCode := normalizeNobarCode(code)

	s.mu.Lock()
	defer s.mu.Unlock()

	room, ok := s.rooms[normCode]
	if !ok {
		return domain.NobarRoomState{}, domain.ErrNobarRoomNotFound
	}
	if userID != room.state.HostUserID {
		return domain.NobarRoomState{}, domain.ErrNobarForbidden
	}
	if in.Action == domain.NobarControlEpisode && room.state.MediaType != "series" {
		return domain.NobarRoomState{}, fmt.Errorf("%w: episode control is only valid for series rooms", domain.ErrNobarInvalidInput)
	}

	now := s.clock.Now()
	switch in.Action {
	case domain.NobarControlPlay:
		room.state.Playing = true
		room.state.PositionSec = in.PositionSec
	case domain.NobarControlPause:
		room.state.Playing = false
		room.state.PositionSec = in.PositionSec
	case domain.NobarControlSeek:
		room.state.PositionSec = in.PositionSec
	case domain.NobarControlEpisode:
		room.state.SeasonNumber = in.SeasonNumber
		room.state.EpisodeNumber = in.EpisodeNumber
		room.state.PositionSec = in.PositionSec
		room.state.Playing = true
	}
	room.state.UpdatedAt = now
	room.lastActivityAt = now

	stateCopy := room.state
	room.broadcastLocked(0, domain.NobarEvent{
		Type:  domain.NobarEventSync,
		State: &stateCopy,
	})

	return stateCopy, nil
}

// SendChat validates and appends a chat message to the room's 50-message ring buffer and broadcasts it.
func (s *NobarService) SendChat(ctx context.Context, userID int64, code, rawText string) (domain.NobarChatMessage, error) {
	text, err := domain.ValidateNobarChatText(rawText)
	if err != nil {
		return domain.NobarChatMessage{}, err
	}

	normCode := normalizeNobarCode(code)
	if !s.roomExists(normCode) {
		return domain.NobarChatMessage{}, domain.ErrNobarRoomNotFound
	}

	user, err := s.users.ByID(ctx, userID)
	if err != nil {
		return domain.NobarChatMessage{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	room, ok := s.rooms[normCode]
	if !ok {
		return domain.NobarChatMessage{}, domain.ErrNobarRoomNotFound
	}

	now := s.clock.Now()
	msg := domain.NobarChatMessage{
		ID:          fmt.Sprintf("msg-%d", s.nextMsgID.Add(1)),
		UserID:      user.ID,
		Username:    user.Username,
		DisplayName: user.DisplayName,
		IsHost:      user.ID == room.state.HostUserID,
		Text:        text,
		SentAt:      now,
	}

	room.messages = append(room.messages, msg)
	if len(room.messages) > nobarMaxMessages {
		trimmed := make([]domain.NobarChatMessage, nobarMaxMessages)
		copy(trimmed, room.messages[len(room.messages)-nobarMaxMessages:])
		room.messages = trimmed
	}
	room.lastActivityAt = now

	msgCopy := msg
	room.broadcastLocked(0, domain.NobarEvent{
		Type:    domain.NobarEventChat,
		Message: &msgCopy,
	})

	return msg, nil
}

// Subscribe registers an SSE event channel for userID in the given room and tracks multi-tab presence.
func (s *NobarService) Subscribe(ctx context.Context, userID int64, code string) (domain.NobarRoomSnapshot, <-chan domain.NobarEvent, func(), error) {
	normCode := normalizeNobarCode(code)
	if !s.roomExists(normCode) {
		return domain.NobarRoomSnapshot{}, nil, nil, domain.ErrNobarRoomNotFound
	}

	user, err := s.users.ByID(ctx, userID)
	if err != nil {
		return domain.NobarRoomSnapshot{}, nil, nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	room, ok := s.rooms[normCode]
	if !ok {
		return domain.NobarRoomSnapshot{}, nil, nil, domain.ErrNobarRoomNotFound
	}

	subID := s.nextSubID.Add(1)
	ch := make(chan domain.NobarEvent, nobarSubBufferSize)
	room.subs[subID] = ch
	room.lastActivityAt = s.clock.Now()

	joined := false
	if entry, exists := room.presence[user.ID]; exists {
		entry.connCount++
	} else {
		room.joinSeq++
		room.presence[user.ID] = &nobarPresenceEntry{
			participant: domain.NobarParticipant{
				UserID:      user.ID,
				Username:    user.Username,
				DisplayName: user.DisplayName,
				IsHost:      user.ID == room.state.HostUserID,
			},
			connCount: 1,
			joinedSeq: room.joinSeq,
		}
		joined = true
	}

	snap := room.snapshot()
	if joined {
		room.broadcastLocked(subID, domain.NobarEvent{
			Type:         domain.NobarEventPresence,
			Participants: snap.Participants,
		})
	}

	var once sync.Once
	unsubscribe := func() {
		once.Do(func() {
			s.unsubscribe(normCode, user.ID, subID)
		})
	}

	return snap, ch, unsubscribe, nil
}

// PruneExpired removes empty rooms whose last activity exceeds maxIdle, returning the number pruned.
func (s *NobarService) PruneExpired(now time.Time, maxIdle time.Duration) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	pruned := 0
	for code, room := range s.rooms {
		if len(room.subs) == 0 && now.Sub(room.lastActivityAt) > maxIdle {
			delete(s.rooms, code)
			pruned++
		}
	}
	return pruned
}

func (s *NobarService) unsubscribe(normCode string, userID int64, subID uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	room, ok := s.rooms[normCode]
	if !ok {
		return
	}

	ch, exists := room.subs[subID]
	if !exists {
		return
	}
	delete(room.subs, subID)
	close(ch)
	room.lastActivityAt = s.clock.Now()

	entry, hasPresence := room.presence[userID]
	if !hasPresence {
		return
	}
	entry.connCount--
	if entry.connCount <= 0 {
		delete(room.presence, userID)
		room.broadcastLocked(0, domain.NobarEvent{
			Type:         domain.NobarEventPresence,
			Participants: room.participantsLocked(),
		})
	}
}

func (s *NobarService) roomExists(normCode string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.rooms[normCode]
	return ok
}

func (s *NobarService) generateUniqueCodeLocked() (string, error) {
	maxIdx := big.NewInt(int64(len(nobarCodeAlphabet)))
	for {
		var b strings.Builder
		b.Grow(nobarCodeLength)
		for i := 0; i < nobarCodeLength; i++ {
			n, err := rand.Int(rand.Reader, maxIdx)
			if err != nil {
				return "", fmt.Errorf("generate room code: %w", err)
			}
			b.WriteByte(nobarCodeAlphabet[n.Int64()])
		}
		code := b.String()
		if _, exists := s.rooms[code]; !exists {
			return code, nil
		}
	}
}

func normalizeNobarCode(code string) string {
	return strings.ToUpper(strings.TrimSpace(code))
}

func (r *nobarRoom) snapshot() domain.NobarRoomSnapshot {
	msgs := make([]domain.NobarChatMessage, len(r.messages))
	copy(msgs, r.messages)
	return domain.NobarRoomSnapshot{
		State:        r.state,
		Participants: r.participantsLocked(),
		Messages:     msgs,
	}
}

func (r *nobarRoom) participantsLocked() []domain.NobarParticipant {
	entries := make([]*nobarPresenceEntry, 0, len(r.presence))
	for _, e := range r.presence {
		entries = append(entries, e)
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].participant.IsHost != entries[j].participant.IsHost {
			return entries[i].participant.IsHost
		}
		return entries[i].joinedSeq < entries[j].joinedSeq
	})

	out := make([]domain.NobarParticipant, len(entries))
	for i, e := range entries {
		out[i] = e.participant
	}
	return out
}

func (r *nobarRoom) broadcastLocked(excludeSubID uint64, ev domain.NobarEvent) {
	for id, ch := range r.subs {
		if id == excludeSubID {
			continue
		}
		select {
		case ch <- ev:
		default:
		}
	}
}
