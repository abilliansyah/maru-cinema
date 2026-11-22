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
	if len(body) > 0 && resp.StatusCode == 200 {
		if len(body) > 500 {
			fmt.Println(string(body[:500]) + "...\n")
		} else {
			fmt.Println(string(body))
		}
	}
}

func main() {
	// seriesId: d6ced27e-26d3-4237-b21e-c35aa65837bd, seasonId: 2f623136-539a-4279-9d36-dc22d453fb5e
	test("https://z2.idlixku.com/api/series/happy-anding-2026/seasons/1")
	test("https://z2.idlixku.com/api/series/d6ced27e-26d3-4237-b21e-c35aa65837bd/seasons/1")
	test("https://z2.idlixku.com/api/seasons/2f623136-539a-4279-9d36-dc22d453fb5e")
	test("https://z2.idlixku.com/api/seasons/2f623136-539a-4279-9d36-dc22d453fb5e/episodes")
	test("https://z2.idlixku.com/api/series/happy-anding-2026/season/1")
}

