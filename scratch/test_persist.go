//go:build ignore

package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

type idlixSeriesDetail struct {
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

type idlixSeasonDetail struct {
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

func main() {
	db, err := sql.Open("mysql", "root:@tcp(127.0.0.1:3306)/film_api?parseTime=true")
	if err != nil {
		panic(err)
	}
	defer db.Close()

	client := &http.Client{Timeout: 10 * time.Second}
	slug := "breaking-bad-2008"

	var seriesID int64
	err = db.QueryRow("SELECT id FROM series WHERE slug = ?", slug).Scan(&seriesID)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Testing auto-populate for %s (Series ID: %d)\n", slug, seriesID)

	req, _ := http.NewRequest("GET", "https://z2.idlixku.com/api/series/"+slug, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	var detail idlixSeriesDetail
	json.NewDecoder(resp.Body).Decode(&detail)
	fmt.Printf("Got %d seasons from IDLIX API\n", len(detail.Seasons))

	ctx := context.Background()
	for _, s := range detail.Seasons {
		poster := s.PosterPath
		if poster != "" && !strings.HasPrefix(poster, "http") {
			poster = "https://image.tmdb.org/t/p/w500" + poster
		}
		res, err := db.ExecContext(ctx, `
			INSERT INTO series_seasons (series_id, idlix_season_id, season_number, name, overview, poster_path, air_date, episode_count)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)
			ON DUPLICATE KEY UPDATE name=VALUES(name), episode_count=VALUES(episode_count), poster_path=VALUES(poster_path)
		`, seriesID, s.ID, s.SeasonNumber, s.Name, s.Overview, poster, s.AirDate, s.EpisodeCount)
		if err != nil {
			fmt.Printf("Season err: %v\n", err)
			continue
		}
		snID, _ := res.LastInsertId()
		if snID == 0 {
			db.QueryRowContext(ctx, "SELECT id FROM series_seasons WHERE series_id=? AND season_number=?", seriesID, s.SeasonNumber).Scan(&snID)
		}
		fmt.Printf("Saved Season %d (DB ID: %d)\n", s.SeasonNumber, snID)

		// Fetch Season 1 episodes for test
		if s.SeasonNumber == 1 {
			sReq, _ := http.NewRequest("GET", fmt.Sprintf("https://z2.idlixku.com/api/series/%s/season/%d", slug, s.SeasonNumber), nil)
			sReq.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
			sReq.Header.Set("Accept", "application/json")
			sResp, err := client.Do(sReq)
			if err == nil && sResp.StatusCode == 200 {
				var sData idlixSeasonDetail
				json.NewDecoder(sResp.Body).Decode(&sData)
				sResp.Body.Close()
				fmt.Printf("Got %d episodes for Season 1\n", len(sData.Season.Episodes))
				for _, ep := range sData.Season.Episodes {
					still := ep.StillPath
					if still != "" && !strings.HasPrefix(still, "http") {
						still = "https://image.tmdb.org/t/p/w500" + still
					}
					stream := fmt.Sprintf("https://z2.idlixku.com/series/%s?s=%d&e=%d", slug, s.SeasonNumber, ep.EpisodeNumber)
					db.ExecContext(ctx, `
						INSERT INTO series_episodes (series_id, season_id, idlix_episode_id, episode_number, name, overview, still_path, air_date, runtime_min, stream_url)
						VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
						ON DUPLICATE KEY UPDATE name=VALUES(name), still_path=VALUES(still_path), overview=VALUES(overview)
					`, seriesID, snID, ep.ID, ep.EpisodeNumber, ep.Name, ep.Overview, still, ep.AirDate, ep.Runtime, stream)
				}
			}
		}
	}
	fmt.Println("Done test auto-populate!")
}

