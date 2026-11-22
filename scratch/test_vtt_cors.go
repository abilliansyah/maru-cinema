//go:build ignore

package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {
	client := &http.Client{Timeout: 10 * time.Second}
	vttURL := "https://e2e.majorplay.net/v/7fea637fd6d02b8f0adf6f7dc36aed93/subs-legacy/d3f00a1c6e30cc1c352544e5c3c7c214.vtt"
	req, _ := http.NewRequest("GET", vttURL, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	req.Header.Set("Origin", "http://localhost:3000")
	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	fmt.Println("VTT Status:", resp.StatusCode)
	fmt.Println("Access-Control-Allow-Origin:", resp.Header.Get("Access-Control-Allow-Origin"))
	fmt.Println("Content-Type:", resp.Header.Get("Content-Type"))
}

