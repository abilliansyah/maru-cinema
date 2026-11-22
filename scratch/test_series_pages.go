//go:build ignore

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

func checkSeriesPagination() {
	client := &http.Client{Timeout: 10 * time.Second}
	for p := 1; p <= 3; p++ {
		u := fmt.Sprintf("https://z2.idlixku.com/api/series?page=%d", p)
		req, _ := http.NewRequest("GET", u, nil)
		req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
		req.Header.Set("Accept", "application/json, text/plain, */*")
		resp, err := client.Do(req)
		if err != nil {
			fmt.Println(err)
			return
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		var res struct {
			Data []struct {
				Title string `json:"title"`
				Slug  string `json:"slug"`
			} `json:"data"`
			Pagination struct {
				Page       int `json:"page"`
				TotalPages int `json:"totalPages"`
				TotalCount int `json:"totalCount"`
			} `json:"pagination"`
		}
		json.Unmarshal(body, &res)
		fmt.Printf("Page %d: Got %d items, Pagination: %+v\n", p, len(res.Data), res.Pagination)
		if len(res.Data) > 0 {
			fmt.Printf("  First item: %s (%s)\n", res.Data[0].Title, res.Data[0].Slug)
		}
	}
}

func main() {
	checkSeriesPagination()
}

