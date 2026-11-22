//go:build ignore

package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

func main() {
	client := &http.Client{Timeout: 15 * time.Second}
	req, err := http.NewRequest("GET", "https://z2.idlixku.com/api/browse?type=movie&page=297", nil)
	if err != nil {
		fmt.Println("req err:", err)
		return
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("client err:", err)
		return
	}
	defer resp.Body.Close()

	var res struct {
		Pagination struct {
			TotalPages int `json:"totalPages"`
			TotalCount int `json:"totalCount"`
		} `json:"pagination"`
		Data []struct {
			Title string `json:"title"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		fmt.Println("decode err:", err)
		return
	}
	fmt.Printf("TotalPages: %d | TotalCount: %d | Items on page 297: %d\n", res.Pagination.TotalPages, res.Pagination.TotalCount, len(res.Data))
}

