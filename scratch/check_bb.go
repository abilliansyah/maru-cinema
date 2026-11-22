//go:build ignore

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func main() {
	req, _ := http.NewRequest("GET", "https://z2.idlixku.com/api/series/breaking-bad-2008", nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	req.Header.Set("Accept", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer resp.Body.Close()
	fmt.Println("Status:", resp.StatusCode)
	body, _ := io.ReadAll(resp.Body)
	var res struct {
		Title   string `json:"title"`
		Seasons []struct {
			ID           string `json:"id"`
			SeasonNumber int    `json:"seasonNumber"`
			Name         string `json:"name"`
			EpisodeCount int    `json:"episodeCount"`
		} `json:"seasons"`
	}
	json.Unmarshal(body, &res)
	fmt.Printf("Title: %s, Seasons: %d\n", res.Title, len(res.Seasons))
	for _, s := range res.Seasons {
		fmt.Printf(" - Season %d: %s (%d episodes, ID: %s)\n", s.SeasonNumber, s.Name, s.EpisodeCount, s.ID)
	}
}

