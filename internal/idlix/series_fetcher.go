package idlix

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/service"
)

// SeriesFetcher implements service.SeriesDataFetcher using IDLIX mirrors.
type SeriesFetcher struct {
	mirrors *MirrorManager
	client  *http.Client
}

// Compile-time assertion that SeriesFetcher implements service.SeriesDataFetcher.
var _ service.SeriesDataFetcher = (*SeriesFetcher)(nil)

// NewSeriesFetcher constructs a SeriesFetcher with injected MirrorManager.
func NewSeriesFetcher(mirrors *MirrorManager) *SeriesFetcher {
	return &SeriesFetcher{
		mirrors: mirrors,
		client: &http.Client{
			Timeout: 15 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        10,
				IdleConnTimeout:     30 * time.Second,
				DisableCompression: false,
				TLSClientConfig: &tls.Config{
					InsecureSkipVerify: true,
				},
			},
		},
	}
}

// FetchSeasons loads season metadata for a series from the upstream IDLIX mirror.
func (f *SeriesFetcher) FetchSeasons(ctx context.Context, seriesSlug string) (string, string, []domain.Season, error) {
	baseURL := f.mirrors.GetActiveMirror()
	reqURL := fmt.Sprintf("%s/api/series/%s", baseURL, seriesSlug)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return "", "", nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	req.Header.Set("Accept", "application/json, text/plain, */*")

	resp, err := f.client.Do(req)
	if err != nil {
		return "", "", nil, fmt.Errorf("calling upstream: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", "", nil, fmt.Errorf("upstream returned status %d", resp.StatusCode)
	}

	var detail struct {
		Overview   string `json:"overview"`
		TrailerURL string `json:"trailerUrl"`
		Seasons    []struct {
			ID           string `json:"id"`
			SeasonNumber int    `json:"seasonNumber"`
			Name         string `json:"name"`
			Overview     string `json:"overview"`
			PosterPath   string `json:"posterPath"`
			AirDate      string `json:"airDate"`
			EpisodeCount int    `json:"episodeCount"`
		} `json:"seasons"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&detail); err != nil {
		return "", "", nil, fmt.Errorf("decoding response: %w", err)
	}

	var seasons []domain.Season
	for _, raw := range detail.Seasons {
		poster := raw.PosterPath
		if poster != "" && !strings.HasPrefix(poster, "http") {
			poster = "https://image.tmdb.org/t/p/w500" + poster
		}

		seasons = append(seasons, domain.Season{
			IDLIXSeasonID: raw.ID,
			SeasonNumber:  raw.SeasonNumber,
			Name:          raw.Name,
			Overview:      raw.Overview,
			PosterPath:    poster,
			AirDate:       raw.AirDate,
			EpisodeCount:  raw.EpisodeCount,
		})
	}

	return detail.Overview, detail.TrailerURL, seasons, nil
}

// FetchEpisodes loads episodes for a given season from the upstream IDLIX mirror.
func (f *SeriesFetcher) FetchEpisodes(ctx context.Context, seriesSlug string, seasonNum int, seriesID, seasonID int64) ([]domain.Episode, error) {
	baseURL := f.mirrors.GetActiveMirror()
	reqURL := fmt.Sprintf("%s/api/series/%s/seasons/%d", baseURL, seriesSlug, seasonNum)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	req.Header.Set("Accept", "application/json, text/plain, */*")

	resp, err := f.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calling upstream: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("upstream returned status %d", resp.StatusCode)
	}

	var data struct {
		Season struct {
			Episodes []struct {
				ID            string `json:"id"`
				EpisodeNumber int    `json:"episodeNumber"`
				Name          string `json:"name"`
				Overview      string `json:"overview"`
				StillPath     string `json:"stillPath"`
				AirDate       string `json:"airDate"`
				Runtime       int    `json:"runtime"`
			} `json:"episodes"`
		} `json:"season"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	var episodes []domain.Episode
	for _, rawEp := range data.Season.Episodes {
		still := rawEp.StillPath
		if still != "" && !strings.HasPrefix(still, "http") {
			still = "https://image.tmdb.org/t/p/w500" + still
		}
		stream := fmt.Sprintf("%s/series/%s?s=%d&e=%d", baseURL, seriesSlug, seasonNum, rawEp.EpisodeNumber)

		episodes = append(episodes, domain.Episode{
			SeriesID:       seriesID,
			SeasonID:       seasonID,
			IDLIXEpisodeID: rawEp.ID,
			EpisodeNumber:  rawEp.EpisodeNumber,
			Name:           rawEp.Name,
			Overview:       rawEp.Overview,
			StillPath:      still,
			AirDate:        rawEp.AirDate,
			RuntimeMin:     rawEp.Runtime,
			StreamURL:      stream,
		})
	}

	return episodes, nil
}
