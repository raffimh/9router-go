package providers

import (
	"slices"
	"testing"
)

// inferhub-image ports the Node fork's P12: an operator-supplied Inferhub
// text-to-image lane that is not in the upstream catalog. The four things that
// make it addressable are pinned here:
//
//  1. a KnownProviders entry with an ImageURL (resolveModel + getProviderConfig),
//  2. a ProviderModels catalog so /v1/models/image can list real model ids,
//  3. registry metadata so the dashboard shows a Text-to-Image card, and
//  4. defaultBody{complexity:"medium"} for the codex lane.
func TestInferhubImageProviderIsAddressable(t *testing.T) {
	cfg, ok := KnownProviders["inferhub-image"]
	if !ok {
		t.Fatal("KnownProviders is missing inferhub-image")
	}
	if got, want := cfg.ImageURL, "https://api.inferhub.dev/v1/images/generations"; got != want {
		t.Errorf("ImageURL = %q, want %q", got, want)
	}
	if cfg.AuthHeader != "Authorization" || cfg.AuthScheme != "bearer" {
		t.Errorf("auth = %q/%q, want Authorization/bearer", cfg.AuthHeader, cfg.AuthScheme)
	}
	if got := cfg.DefaultBody["complexity"]; got != "medium" {
		t.Errorf("DefaultBody[complexity] = %v, want medium", got)
	}

	wantModels := []string{
		"cx/gpt-image-2-codex",
		"gpt-image-2-codex",
		"cbcn/hunyuan-image-alpha",
		"alitp/qwen-image-3.0-pro",
	}
	models := GetProviderModels("inferhub-image")
	if !slices.Equal(models, wantModels) {
		t.Fatalf("GetProviderModels(inferhub-image) = %v, want %v", models, wantModels)
	}
	for _, id := range models {
		if !IsImageModelID(id) {
			t.Errorf("%q would not be listed by /v1/models/image", id)
		}
	}

	listed := ImageModelsForProvider("inferhub-image")
	if !slices.Equal(listed, wantModels) {
		t.Errorf("ImageModelsForProvider = %v, want %v", listed, wantModels)
	}

	meta, ok := ProviderRegistry["inferhub-image"]
	if !ok {
		t.Fatal("ProviderRegistry is missing inferhub-image")
	}
	if meta.Name != "Inferhub" {
		t.Errorf("meta.Name = %q, want Inferhub", meta.Name)
	}
	if !slices.Contains(meta.ServiceKinds, "image") {
		t.Errorf("meta.ServiceKinds = %v, want to contain image", meta.ServiceKinds)
	}
	if got := GetProviderAlias("inferhub-image"); got != "inferhub-image" {
		t.Errorf("GetProviderAlias = %q, want inferhub-image (must round-trip a copied id)", got)
	}
}
