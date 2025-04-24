package home_test

import (
	"encoding/json"
	"net/http"
	"testing"
)

// Every genre, mood and style gets a backdrop to stand behind its tile.
func TestArtGivesEachTileABackdrop(t *testing.T) {
	srv, _, asked := setup(t)
	res, err := http.Get(srv.URL + "/api/art")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var art struct {
		Genres   map[string]string `json:"genres"`
		Moods    map[string]string `json:"moods"`
		Styles   map[string]string `json:"styles"`
		Complete bool              `json:"complete"`
	}
	if err := json.NewDecoder(res.Body).Decode(&art); err != nil {
		t.Fatal(err)
	}
	if art.Moods["funny"] == "" || art.Moods["nostalgic"] == "" || art.Styles["twists"] == "" || !art.Complete {
		t.Fatalf("art: %+v", art)
	}
	for k, v := range art.Genres {
		if v == "" {
			t.Fatalf("genre %s has no backdrop", k)
		}
	}
	n := len(*asked)
	http.Get(srv.URL + "/api/art")
	if len(*asked) != n {
		t.Fatalf("art should be cached, asked %d more", len(*asked)-n)
	}
}
