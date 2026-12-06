package media

import (
	json "encoding/json/v2"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"9router/proxy/internal/db"
	"9router/proxy/internal/providers"
)

// P12: an Inferhub connection has no baseUrl in its data — the endpoint lives
// in the provider registry — and the codex image lane needs defaultBody
// {complexity:"medium"} when the client omits it. This pins the whole forward:
// URL from ImageURL, bearer key from the connection, model rewritten to the
// vendor id, and the default merged without overriding a client value.
func TestHandleImages_InferhubImageURLAndDefaultBody(t *testing.T) {
	var gotPath, gotAuth string
	var captured map[string]any
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &captured)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"created":1,"data":[{"url":"https://example.com/i.png"}]}`))
	}))
	defer upstream.Close()

	orig := providers.KnownProviders["inferhub-image"]
	cfg := orig
	cfg.ImageURL = upstream.URL + "/v1/images/generations"
	providers.KnownProviders["inferhub-image"] = cfg
	t.Cleanup(func() { providers.KnownProviders["inferhub-image"] = orig })

	database, cleanup := setupMultimodalTestDB(t)
	defer cleanup()
	data, _ := json.Marshal(map[string]any{"apiKey": "sk-inferhub"})
	if _, err := database.Exec(`INSERT INTO providerConnections (id, provider, authType, name, priority, isActive, data, createdAt, updatedAt) VALUES
		('conn-ih', 'inferhub-image', 'apikey', 'Inferhub', 1, 1, ?, '2026-07-18T00:00:00Z', '2026-07-18T00:00:00Z')`, string(data)); err != nil {
		t.Fatalf("seed inferhub connection: %v", err)
	}
	handler := newTestMediaHandler(db.NewRepo(database))

	post := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "/v1/images/generations", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.HandleImages(rec, req)
		return rec
	}

	rec := post(`{"model":"inferhub-image/alitp/qwen-image-3.0-pro","prompt":"a red cube","n":1}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if want := "/v1/images/generations"; gotPath != want {
		t.Errorf("upstream path = %q, want %q", gotPath, want)
	}
	if want := "Bearer sk-inferhub"; gotAuth != want {
		t.Errorf("Authorization = %q, want %q", gotAuth, want)
	}
	if got, want := captured["model"], "alitp/qwen-image-3.0-pro"; got != want {
		t.Errorf("model = %v, want %v (provider prefix must be stripped)", got, want)
	}
	if got := captured["complexity"]; got != "medium" {
		t.Errorf("complexity = %v, want the default medium", got)
	}

	// A client value must win over the provider default.
	rec = post(`{"model":"inferhub-image/alitp/qwen-image-3.0-pro","prompt":"a red cube","complexity":"high"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if got := captured["complexity"]; got != "high" {
		t.Errorf("complexity = %v, want the client's high", got)
	}
}
