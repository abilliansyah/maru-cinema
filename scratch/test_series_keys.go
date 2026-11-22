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
	req, _ := http.NewRequest("GET", "https://z2.idlixku.com/api/series/happy-anding-2026", nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	req.Header.Set("Accept", "application/json, text/plain, */*")
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var m map[string]any
	json.Unmarshal(body, &m)
	fmt.Println("Keys in series detail:")
	for k := range m {
		fmt.Printf(" - %s\n", k)
	}
	if seasons, ok := m["seasons"]; ok {
		sBytes, _ := json.MarshalIndent(seasons, "", "  ")
		if len(sBytes) > 1000 {
			fmt.Printf("Seasons (%d bytes):\n%s...\n", len(sBytes), string(sBytes[:1000]))
		} else {
			fmt.Printf("Seasons:\n%s\n", string(sBytes))
		}
	}
}

