package handlerutil

import (
	json "encoding/json/v2"
	"testing"
)

func TestMergeDefaultBody(t *testing.T) {
	defaults := map[string]any{"complexity": "medium"}

	tests := []struct {
		name string
		body string
		want map[string]any
	}{
		{
			name: "adds a missing key",
			body: `{"model":"alitp/qwen-image-3.0-pro","prompt":"a cube"}`,
			want: map[string]any{"model": "alitp/qwen-image-3.0-pro", "prompt": "a cube", "complexity": "medium"},
		},
		{
			name: "client value wins",
			body: `{"model":"m","prompt":"p","complexity":"high"}`,
			want: map[string]any{"model": "m", "prompt": "p", "complexity": "high"},
		},
		{
			name: "explicit null still wins",
			body: `{"model":"m","complexity":null}`,
			want: map[string]any{"model": "m", "complexity": nil},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MergeDefaultBody([]byte(tt.body), defaults)
			if string(got) == tt.body {
				// A no-op return is only correct when the body already matched.
				var asIs map[string]any
				if err := json.Unmarshal([]byte(tt.body), &asIs); err != nil {
					t.Fatalf("unmarshal input: %v", err)
				}
				for k, v := range tt.want {
					if asIs[k] != v {
						t.Fatalf("body left unchanged although %q should be %v", k, v)
					}
				}
				return
			}
			var gotMap map[string]any
			if err := json.Unmarshal(got, &gotMap); err != nil {
				t.Fatalf("unmarshal output: %v", err)
			}
			if len(gotMap) != len(tt.want) {
				t.Fatalf("got %v, want %v", gotMap, tt.want)
			}
			for k, v := range tt.want {
				if gotMap[k] != v {
					t.Errorf("%s = %v, want %v", k, gotMap[k], v)
				}
			}
		})
	}
}

func TestMergeDefaultBodyLeavesNonObjectsAlone(t *testing.T) {
	defaults := map[string]any{"complexity": "medium"}
	for _, body := range []string{`[]`, `"text"`, `not json`} {
		if got := string(MergeDefaultBody([]byte(body), defaults)); got != body {
			t.Errorf("MergeDefaultBody(%q) = %q, want unchanged", body, got)
		}
	}
	if got := string(MergeDefaultBody([]byte(`{"a":1}`), nil)); got != `{"a":1}` {
		t.Errorf("nil defaults changed the body: %q", got)
	}
}
