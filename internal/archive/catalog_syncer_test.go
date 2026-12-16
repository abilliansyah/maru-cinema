package archive

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/abilliansyah/film-api/internal/idlix"
)

func TestSearchAndImportFromArchive(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/advancedsearch.php":
			_, _ = w.Write([]byte(`{
				"response": {
					"numFound": 1,
					"start": 0,
					"docs": [{
						"identifier": "his_girl_friday",
						"title": "His Girl Friday",
						"year": "1940",
						"description": "<p>Classic screwball comedy.</p>",
						"subject": ["Comedy", "Drama"],
						"runtime": "1:32:00"
					}]
				}
			}`))
		case "/metadata/his_girl_friday":
			_, _ = w.Write([]byte(`{
				"metadata": {
					"title": "His Girl Friday",
					"year": "1940",
					"description": "Classic screwball comedy.",
					"subject": ["Comedy", "Drama"]
				},
				"files": [
					{"name": "his_girl_friday.mp4", "format": "h.264", "size": "575274912", "length": "5520"}
				]
			}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	syncer := NewCatalogSyncer(nil, time.Hour)
	syncer.SetBaseURL(srv.URL)
	syncer.SetHTTPClient(srv.Client())

	results, err := syncer.SearchIDLIX(context.Background(), "His Girl Friday")
	if err != nil {
		t.Fatalf("SearchIDLIX failed: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 search result, got %d", len(results))
	}
	if results[0].Slug != "his_girl_friday" || results[0].ReleaseYear != 1940 || results[0].MediaType != "film" {
		t.Fatalf("unexpected search result: %+v", results[0])
	}

	imported, err := syncer.ImportItem(context.Background(), "film", "https://archive.org/details/his_girl_friday")
	if err != nil {
		t.Fatalf("ImportItem failed: %v", err)
	}
	if imported.Slug != "his-girl-friday" || imported.Title != "His Girl Friday" {
		t.Fatalf("unexpected import result: %+v", imported)
	}

	res := syncer.RunSync(context.Background(), idlix.SyncOptions{
		Target:    "movies",
		Mode:      "backfill",
		StartPage: 1,
		Pages:     1,
	})
	if res.Error != "" {
		t.Fatalf("RunSync error: %s", res.Error)
	}
	if res.MoviesAdded != 1 || res.PagesScanned != 1 {
		t.Fatalf("unexpected sync result: %+v", res)
	}
}

func TestParseRuntimeMinutes(t *testing.T) {
	if got := parseRuntimeMinutes("1:32:00"); got != 92 {
		t.Fatalf("got %d, want 92", got)
	}
	if got := parseRuntimeMinutes("5520"); got != 92 {
		t.Fatalf("got %d, want 92", got)
	}
	if got := parseRuntimeMinutes("95 min"); got != 95 {
		t.Fatalf("got %d, want 95", got)
	}
}
