//go:build ignore

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

func testURL(u string) {
	client := &http.Client{Timeout: 10 * time.Second}
	req, _ := http.NewRequest("GET", u, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	req.Header.Set("Accept", "application/json, text/plain, */*")
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("URL: %s -> Error: %v\n", u, err)
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("URL: %s -> Status: %d, Len: %d\n", u, resp.StatusCode, len(body))
	if len(body) > 0 {
		var preview any
		if err := json.Unmarshal(body, &preview); err == nil {
			previewBytes, _ := json.MarshalIndent(preview, "", "  ")
			if len(previewBytes) > 1500 {
				fmt.Println(string(previewBytes[:1500]) + "...\n(truncated)")
			} else {
				fmt.Println(string(previewBytes))
			}
		} else {
			if len(body) > 500 {
				fmt.Println(string(body[:500]))
			} else {
				fmt.Println(string(body))
			}
		}
	}
}

func main() {
	testURL("https://z2.idlixku.com/api/series")
	testURL("https://z2.idlixku.com/api/browse?type=tv&page=1")
	testURL("https://z2.idlixku.com/api/browse?type=series&page=1")
}

