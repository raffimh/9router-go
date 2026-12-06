package chat

import (
	json "encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"9router/proxy/internal/db"
)

// P12: /v1/models/image must publish the Inferhub models as
// "inferhub-image/<model>" — the id POST /v1/images/generations resolves —
// rather than the bare provider alias, so discovery is round-trippable.
func TestHandleModelLookup_ImageListsInferhubModels(t *testing.T) {
	database, cleanup := setupChatTestDB(t)
	defer cleanup()
	handler := NewChatHandler(db.NewRepo(database))

	req := httptest.NewRequest("GET", "/v1/models/image", nil)
	rec := httptest.NewRecorder()
	handler.HandleModelLookup(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp struct {
		Data []struct {
			ID      string `json:"id"`
			Kind    string `json:"kind"`
			OwnedBy string `json:"owned_by"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	var got []string
	for _, m := range resp.Data {
		if !strings.HasPrefix(m.ID, "inferhub-image/") {
			continue
		}
		got = append(got, m.ID)
		if m.Kind != "image" {
			t.Errorf("%s kind = %q, want image", m.ID, m.Kind)
		}
		if m.OwnedBy != "inferhub-image" {
			t.Errorf("%s owned_by = %q, want inferhub-image", m.ID, m.OwnedBy)
		}
	}
	slices.Sort(got)
	want := []string{
		"inferhub-image/alitp/qwen-image-3.0-pro",
		"inferhub-image/cbcn/hunyuan-image-alpha",
		"inferhub-image/cx/gpt-image-2-codex",
		"inferhub-image/gpt-image-2-codex",
	}
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("inferhub image ids = %v, want %v", got, want)
	}
}
