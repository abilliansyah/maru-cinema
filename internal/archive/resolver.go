package archive

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/abilliansyah/film-api/internal/domain"
)

const (
	// DefaultBaseURL is the public Internet Archive base URL.
	DefaultBaseURL = "https://archive.org"

	defaultUserAgent = "MARUCinema/1.0 (+https://archive.org)"
	maxCacheEntries  = 1000
	streamCacheTTL   = 2 * time.Hour
	maxSubtitleBytes = 2 << 20
)

// ErrInvalidIdentifier is returned when an Internet Archive identifier fails validation.
var ErrInvalidIdentifier = errors.New("invalid internet archive identifier")

// ErrNoPlayableStream is returned when an Internet Archive item has no playable MP4 file.
var ErrNoPlayableStream = errors.New("no playable mp4 stream found on internet archive")

// ErrSubtitleNotFound is returned when a requested subtitle file is missing or not allowlisted.
var ErrSubtitleNotFound = errors.New("subtitle file not found on internet archive")

var (
	validIdentifierRe = regexp.MustCompile(`^[a-zA-Z0-9._-]+$`)
	srtTimestampRe    = regexp.MustCompile(`(\d{2}:\d{2}:\d{2}),(\d{3})`)
)

type cachedStream struct {
	info      domain.PlaybackInfo
	expiresAt time.Time
}

type metadataResponse struct {
	Metadata map[string]any `json:"metadata"`
	Files    []archiveFile  `json:"files"`
}

type archiveFile struct {
	Name   string `json:"name"`
	Format string `json:"format"`
	Size   string `json:"size"`
	Length string `json:"length"`
}

// Resolver resolves direct playable MP4 stream URLs and WebVTT subtitles from Internet Archive.
type Resolver struct {
	mu       sync.RWMutex
	cache    map[string]cachedStream
	inflight map[string]chan struct{}
	baseURL  string
	client   *http.Client
}

// NewResolver constructs an Internet Archive stream resolver.
func NewResolver() *Resolver {
	return &Resolver{
		cache:    make(map[string]cachedStream),
		inflight: make(map[string]chan struct{}),
		baseURL:  DefaultBaseURL,
		client: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

// SetBaseURL overrides the Internet Archive base URL (primarily for testing).
func (r *Resolver) SetBaseURL(baseURL string) {
	trimmed := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if trimmed == "" {
		return
	}
	r.mu.Lock()
	r.baseURL = trimmed
	r.mu.Unlock()
}

// SetHTTPClient overrides the HTTP client used for metadata requests.
func (r *Resolver) SetHTTPClient(client *http.Client) {
	if client == nil {
		return
	}
	r.mu.Lock()
	r.client = client
	r.mu.Unlock()
}

// ExtractIdentifier extracts and validates an Internet Archive identifier from a URL,
// archive:// URI, or raw identifier string.
func ExtractIdentifier(raw string) (string, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", false
	}

	if strings.HasPrefix(strings.ToLower(trimmed), "archive://") {
		id := strings.Trim(strings.TrimSpace(trimmed[len("archive://"):]), "/")
		if validIdentifierRe.MatchString(id) {
			return id, true
		}
		return "", false
	}

	if strings.HasPrefix(strings.ToLower(trimmed), "http://") || strings.HasPrefix(strings.ToLower(trimmed), "https://") {
		u, err := url.Parse(trimmed)
		if err != nil {
			return "", false
		}
		host := strings.ToLower(u.Hostname())
		if host != "archive.org" && !strings.HasSuffix(host, ".archive.org") {
			return "", false
		}
		parts := strings.Split(strings.Trim(u.Path, "/"), "/")
		if len(parts) >= 2 {
			switch strings.ToLower(parts[0]) {
			case "details", "download", "metadata", "embed":
				id := strings.TrimSpace(parts[1])
				if validIdentifierRe.MatchString(id) {
					return id, true
				}
			}
		}
		return "", false
	}

	if validIdentifierRe.MatchString(trimmed) {
		return trimmed, true
	}
	return "", false
}

// IsArchiveReference reports whether a film stream URL points to an Internet Archive details/metadata page or archive:// URI.
func IsArchiveReference(streamURL string) bool {
	lower := strings.ToLower(strings.TrimSpace(streamURL))
	if strings.HasPrefix(lower, "archive://") {
		return true
	}
	if !strings.HasPrefix(lower, "http://") && !strings.HasPrefix(lower, "https://") {
		return false
	}
	u, err := url.Parse(streamURL)
	if err != nil {
		return false
	}
	host := strings.ToLower(u.Hostname())
	if host != "archive.org" && !strings.HasSuffix(host, ".archive.org") {
		return false
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) < 2 {
		return false
	}
	switch strings.ToLower(parts[0]) {
	case "details", "metadata", "embed":
		return validIdentifierRe.MatchString(parts[1])
	default:
		return false
	}
}

// ResolveStream resolves a direct progressive MP4 stream URL (and any WebVTT subtitles)
// for the given Internet Archive identifier.
func (r *Resolver) ResolveStream(ctx context.Context, identifier string) (domain.PlaybackInfo, error) {
	return r.ResolveStreamForSlug(ctx, identifier, "")
}

// ResolveStreamForSlug resolves a direct progressive MP4 stream URL and subtitles for the given
// Internet Archive identifier. When filmSlug is non-empty, both .vtt and .srt subtitles are
// returned pointing to the same-origin /api/films/{slug}/subtitles proxy endpoint.
func (r *Resolver) ResolveStreamForSlug(ctx context.Context, identifier, filmSlug string) (domain.PlaybackInfo, error) {
	id, ok := ExtractIdentifier(identifier)
	if !ok {
		return domain.PlaybackInfo{}, fmt.Errorf("%w: %q", ErrInvalidIdentifier, identifier)
	}
	cacheKey := id + "|" + strings.TrimSpace(filmSlug)

	for {
		r.mu.Lock()
		if entry, exists := r.cache[cacheKey]; exists && time.Now().Before(entry.expiresAt) {
			info := entry.info
			r.mu.Unlock()
			return info, nil
		}
		if waitCh, busy := r.inflight[cacheKey]; busy {
			r.mu.Unlock()
			select {
			case <-waitCh:
				continue
			case <-ctx.Done():
				return domain.PlaybackInfo{}, ctx.Err()
			}
		}
		waitCh := make(chan struct{})
		r.inflight[cacheKey] = waitCh
		baseURL := r.baseURL
		client := r.client
		r.mu.Unlock()

		info, err := fetchArchivePlayback(ctx, client, baseURL, id, strings.TrimSpace(filmSlug))

		r.mu.Lock()
		delete(r.inflight, cacheKey)
		close(waitCh)
		if err == nil && info.URL != "" {
			if len(r.cache) >= maxCacheEntries {
				r.evictExpiredLocked()
				if len(r.cache) >= maxCacheEntries {
					r.cache = make(map[string]cachedStream)
				}
			}
			r.cache[cacheKey] = cachedStream{
				info:      info,
				expiresAt: time.Now().Add(streamCacheTTL),
			}
		}
		r.mu.Unlock()

		return info, err
	}
}

// FetchSubtitleVTT fetches an allowlisted .vtt or .srt file from the given Internet Archive item
// and returns valid WebVTT text.
func (r *Resolver) FetchSubtitleVTT(ctx context.Context, identifier, fileName string) (string, error) {
	id, ok := ExtractIdentifier(identifier)
	if !ok {
		return "", fmt.Errorf("%w: %q", ErrInvalidIdentifier, identifier)
	}
	cleanFile := strings.TrimSpace(fileName)
	if cleanFile == "" || strings.Contains(cleanFile, "..") || strings.Contains(cleanFile, "\\") {
		return "", ErrSubtitleNotFound
	}
	lowerFile := strings.ToLower(cleanFile)
	if !strings.HasSuffix(lowerFile, ".vtt") && !strings.HasSuffix(lowerFile, ".srt") {
		return "", ErrSubtitleNotFound
	}

	r.mu.RLock()
	baseURL := r.baseURL
	client := r.client
	r.mu.RUnlock()

	meta, err := fetchMetadata(ctx, client, baseURL, id)
	if err != nil {
		return "", err
	}

	matched := false
	for _, f := range meta.Files {
		if strings.TrimSpace(f.Name) == cleanFile {
			matched = true
			break
		}
	}
	if !matched {
		return "", ErrSubtitleNotFound
	}

	downloadURL := buildDownloadURL(baseURL, id, cleanFile)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, downloadURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", defaultUserAgent)

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("fetching subtitle from internet archive: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return "", ErrSubtitleNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("internet archive subtitle HTTP %d", resp.StatusCode)
	}

	rawBytes, err := io.ReadAll(io.LimitReader(resp.Body, maxSubtitleBytes+1))
	if err != nil {
		return "", fmt.Errorf("reading subtitle body: %w", err)
	}
	if len(rawBytes) > maxSubtitleBytes {
		return "", fmt.Errorf("subtitle file exceeds maximum size of %d bytes", maxSubtitleBytes)
	}

	text := strings.TrimPrefix(string(rawBytes), "\xef\xbb\xbf")
	if strings.HasSuffix(lowerFile, ".srt") {
		return ConvertSRTToWebVTT(text), nil
	}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	if !strings.HasPrefix(strings.TrimSpace(text), "WEBVTT") {
		text = "WEBVTT\n\n" + text
	}
	return text, nil
}

// ConvertSRTToWebVTT converts SubRip (.srt) text into browser-compatible WebVTT.
func ConvertSRTToWebVTT(srt string) string {
	cleaned := strings.TrimPrefix(srt, "\xef\xbb\xbf")
	cleaned = strings.ReplaceAll(cleaned, "\r\n", "\n")
	cleaned = strings.ReplaceAll(cleaned, "\r", "\n")

	lines := strings.Split(cleaned, "\n")
	for i, line := range lines {
		if strings.Contains(line, "-->") {
			lines[i] = srtTimestampRe.ReplaceAllString(line, "$1.$2")
		}
	}
	return "WEBVTT\n\n" + strings.TrimLeft(strings.Join(lines, "\n"), "\n")
}

func (r *Resolver) evictExpiredLocked() {
	now := time.Now()
	for k, v := range r.cache {
		if now.After(v.expiresAt) {
			delete(r.cache, k)
		}
	}
}

func fetchArchivePlayback(ctx context.Context, client *http.Client, baseURL, identifier, filmSlug string) (domain.PlaybackInfo, error) {
	meta, err := fetchMetadata(ctx, client, baseURL, identifier)
	if err != nil {
		return domain.PlaybackInfo{}, err
	}

	mp4, ok := pickBestMP4(meta.Files)
	if !ok {
		return domain.PlaybackInfo{}, fmt.Errorf("%w: %s", ErrNoPlayableStream, identifier)
	}

	streamURL := buildDownloadURL(baseURL, identifier, mp4.Name)
	subtitles := pickSubtitles(baseURL, identifier, filmSlug, meta.Files)

	return domain.PlaybackInfo{
		URL:       streamURL,
		Subtitles: subtitles,
	}, nil
}

func fetchMetadata(ctx context.Context, client *http.Client, baseURL, identifier string) (metadataResponse, error) {
	endpoint := fmt.Sprintf("%s/metadata/%s", strings.TrimRight(baseURL, "/"), url.PathEscape(identifier))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return metadataResponse{}, err
	}
	req.Header.Set("User-Agent", defaultUserAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return metadataResponse{}, fmt.Errorf("fetching internet archive metadata: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return metadataResponse{}, fmt.Errorf("internet archive metadata HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var meta metadataResponse
	if err := json.NewDecoder(resp.Body).Decode(&meta); err != nil {
		return metadataResponse{}, fmt.Errorf("decoding internet archive metadata: %w", err)
	}
	if len(meta.Files) == 0 && len(meta.Metadata) == 0 {
		return metadataResponse{}, fmt.Errorf("internet archive item %q not found", identifier)
	}
	return meta, nil
}

func pickBestMP4(files []archiveFile) (archiveFile, bool) {
	var best archiveFile
	bestScore := -1
	var bestSize int64 = -1

	for _, f := range files {
		name := strings.TrimSpace(f.Name)
		if name == "" {
			continue
		}
		lowerName := strings.ToLower(name)
		if !strings.HasSuffix(lowerName, ".mp4") {
			continue
		}
		base := path.Base(lowerName)
		if strings.HasPrefix(base, "._") {
			continue
		}

		lowerFmt := strings.ToLower(strings.TrimSpace(f.Format))
		size, _ := strconv.ParseInt(strings.TrimSpace(f.Size), 10, 64)

		score := 10
		switch {
		case strings.Contains(lowerFmt, "h.264") && !strings.Contains(lowerFmt, "512kb"):
			score = 40
		case strings.Contains(lowerFmt, "mpeg4") && !strings.Contains(lowerFmt, "512kb") && !strings.Contains(lowerName, "_512kb"):
			score = 30
		case strings.Contains(lowerFmt, "512kb") || strings.Contains(lowerName, "_512kb"):
			score = 15
		}
		if strings.Contains(lowerName, "sample") || strings.Contains(lowerName, "trailer") {
			score -= 10
		}

		if score > bestScore || (score == bestScore && size > bestSize) {
			best = f
			bestScore = score
			bestSize = size
		}
	}

	if bestScore < 0 {
		return archiveFile{}, false
	}
	return best, true
}

func pickSubtitles(baseURL, identifier, filmSlug string, files []archiveFile) []domain.Subtitle {
	var vtts []archiveFile
	var srts []archiveFile
	for _, f := range files {
		name := strings.TrimSpace(f.Name)
		if name == "" {
			continue
		}
		lower := strings.ToLower(name)
		if strings.HasSuffix(lower, ".vtt") {
			vtts = append(vtts, f)
		} else if filmSlug != "" && strings.HasSuffix(lower, ".srt") {
			srts = append(srts, f)
		}
	}

	ordered := append(vtts, srts...)
	var subs []domain.Subtitle
	for _, f := range ordered {
		name := strings.TrimSpace(f.Name)
		lang := "en"
		label := "English"
		lower := strings.ToLower(name)
		if strings.Contains(lower, ".id.") || strings.Contains(lower, "_id.") || strings.Contains(lower, "indo") {
			lang = "id"
			label = "Bahasa Indonesia"
		}
		src := buildDownloadURL(baseURL, identifier, name)
		if filmSlug != "" {
			src = fmt.Sprintf("/api/films/%s/subtitles?file=%s", url.PathEscape(filmSlug), url.QueryEscape(name))
		}
		subs = append(subs, domain.Subtitle{
			Lang:    lang,
			Label:   label,
			Src:     src,
			Default: len(subs) == 0,
		})
	}
	return subs
}

func buildDownloadURL(baseURL, identifier, fileName string) string {
	cleanBase := strings.TrimRight(baseURL, "/")
	rawParts := strings.Split(strings.TrimPrefix(fileName, "/"), "/")
	escaped := make([]string, 0, len(rawParts))
	for _, p := range rawParts {
		escaped = append(escaped, url.PathEscape(p))
	}
	return fmt.Sprintf("%s/download/%s/%s", cleanBase, url.PathEscape(identifier), strings.Join(escaped, "/"))
}
