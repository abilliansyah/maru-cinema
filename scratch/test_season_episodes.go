//go:build ignore

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

func main() {
	client := &http.Client{Timeout: 10 * time.Second}
	req, _ := http.NewRequest("GET", "https://z2.idlixku.com/api/series/happy-anding-2026/season/1", nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	req.Header.Set("Accept", "application/json, text/plain, */*")
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var res map[string]any
	json.Unmarshal(body, &res)
	if season, ok := res["season"].(map[string]any); ok {
		if episodes, ok := season["episodes"]; ok {
			b, _ := json.MarshalIndent(episodes, "", "  ")
			fmt.Println(string(b))
		}
	}
}

