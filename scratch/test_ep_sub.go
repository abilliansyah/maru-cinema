//go:build ignore

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"time"
)

func main() {
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Timeout: 30 * time.Second, Jar: jar}

	epId := "140cfb94-f674-4797-94c3-61c3d523dbb9"

	req2, _ := http.NewRequest("GET", "https://z2.idlixku.com/api/watch/play-info/episode/"+epId, nil)
	req2.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	req2.Header.Set("Accept", "application/json")
	resp2, _ := client.Do(req2)
	body2, _ := io.ReadAll(resp2.Body)
	resp2.Body.Close()

	var playInfo map[string]any
	json.Unmarshal(body2, &playInfo)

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
	fmt.Println("=== Episode Redeem Response ===")
	for k, v := range redeem {
		fmt.Printf(" - %s: %+v\n", k, v)
	}
}

