//go:build ignore

package main

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

func test(u string) {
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
		if len(body) > 500 {
			fmt.Println(string(body[:500]) + "...\n")
		} else {
			fmt.Println(string(body))
		}
	}
}

func main() {
	epId := "140cfb94-f674-4797-94c3-61c3d523dbb9"
	test("https://z2.idlixku.com/api/watch/play-info/episode/" + epId)
	test("https://z2.idlixku.com/api/watch/session/media?slug=happy-anding-2026&s=1&e=1")
}

