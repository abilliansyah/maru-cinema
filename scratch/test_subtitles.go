//go:build ignore

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"time"
)

func main() {
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Timeout: 30 * time.Second, Jar: jar}

	slug := "inception-2010"

	// 1. Fetch movie API
	req1, _ := http.NewRequest("GET", "https://z2.idlixku.com/api/movies/"+slug, nil)
	req1.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	req1.Header.Set("Accept", "application/json")
	resp1, err := client.Do(req1)
	if err != nil {
		panic(err)
	}
	body1, _ := io.ReadAll(resp1.Body)
	resp1.Body.Close()

	var meta map[string]any
	json.Unmarshal(body1, &meta)
	fmt.Println("=== Movie API Keys ===")
	for k := range meta {
		if strings.Contains(strings.ToLower(k), "sub") || strings.Contains(strings.ToLower(k), "track") || strings.Contains(strings.ToLower(k), "caption") {
			fmt.Printf("Found subtitle field in movie API: %s -> %+v\n", k, meta[k])
		}
	}
	movieId := meta["id"].(string)
	fmt.Printf("Movie ID: %s\n", movieId)

	// 2. Fetch play-info
	req2, _ := http.NewRequest("GET", "https://z2.idlixku.com/api/watch/play-info/movie/"+movieId, nil)
	req2.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	req2.Header.Set("Accept", "application/json")
	resp2, _ := client.Do(req2)
	body2, _ := io.ReadAll(resp2.Body)
	resp2.Body.Close()

	var playInfo map[string]any
	json.Unmarshal(body2, &playInfo)
	fmt.Println("=== PlayInfo Keys ===")
	for k := range playInfo {
		fmt.Printf(" - %s\n", k)
		if strings.Contains(strings.ToLower(k), "sub") || strings.Contains(strings.ToLower(k), "track") || strings.Contains(strings.ToLower(k), "caption") {
			fmt.Printf("Found subtitle field in play-info: %s -> %+v\n", k, playInfo[k])
		}
	}

	gateToken := playInfo["gateToken"].(string)

	// Wait unlock
	unlockAt := int64(playInfo["unlockAt"].(float64))
	serverNow := int64(playInfo["serverNow"].(float64))
	diff := unlockAt - serverNow
	if diff > 0 {
		fmt.Printf("Waiting %d ms for unlock...\n", diff)
		time.Sleep(time.Duration(diff+500) * time.Millisecond)
	}

	// 3. Claim
	claimPayload, _ := json.Marshal(map[string]string{"gateToken": gateToken})
	req3, _ := http.NewRequest("POST", "https://z2.idlixku.com/api/watch/session/claim", bytes.NewBuffer(claimPayload))
	req3.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	req3.Header.Set("Content-Type", "application/json")
	req3.Header.Set("Origin", "https://z2.idlixku.com")
	resp3, _ := client.Do(req3)
	body3, _ := io.ReadAll(resp3.Body)
	resp3.Body.Close()

	var claim map[string]any
	json.Unmarshal(body3, &claim)
	claimStr := claim["claim"].(string)
	redeemUrl := claim["redeemUrl"].(string)

	// 4. Redeem
	redeemPayload, _ := json.Marshal(map[string]string{"claim": claimStr, "mode": "browser"})
	req4, _ := http.NewRequest("POST", "https://z2.idlixku.com/api"+redeemUrl, bytes.NewBuffer(redeemPayload))
	req4.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	req4.Header.Set("Content-Type", "application/json")
	req4.Header.Set("Origin", "https://z2.idlixku.com")
	resp4, _ := client.Do(req4)
	body4, _ := io.ReadAll(resp4.Body)
	resp4.Body.Close()

	var redeem map[string]any
	json.Unmarshal(body4, &redeem)
	fmt.Println("=== Redeem Response Keys ===")
	for k, v := range redeem {
		fmt.Printf(" - %s: %+v\n", k, v)
	}

	streamURL := redeem["url"].(string)
	fmt.Println("Stream URL:", streamURL)

	// 5. If streamURL is a config JSON (e.g. majorplay config-xxx.json), fetch it!
	if strings.Contains(streamURL, "config-") || strings.Contains(streamURL, ".json") {
		req5, _ := http.NewRequest("GET", streamURL, nil)
		req5.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
		req5.Header.Set("Referer", "https://z2.idlixku.com/")
		resp5, err := client.Do(req5)
		if err == nil {
			body5, _ := io.ReadAll(resp5.Body)
			resp5.Body.Close()
			var configMap map[string]any
			if err := json.Unmarshal(body5, &configMap); err == nil {
				fmt.Println("=== Majorplay Config Keys ===")
				for k, v := range configMap {
					if k == "tracks" || strings.Contains(strings.ToLower(k), "sub") || strings.Contains(strings.ToLower(k), "caption") {
						b, _ := json.MarshalIndent(v, "", "  ")
						fmt.Printf("Config Track/Sub (%s):\n%s\n", k, string(b))
					} else {
						fmt.Printf(" - %s\n", k)
					}
				}
			} else {
				fmt.Printf("Config body (len %d): %s\n", len(body5), string(body5[:min(len(body5), 500)]))
			}
		}
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
