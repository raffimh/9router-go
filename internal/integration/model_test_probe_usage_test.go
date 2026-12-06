//go:build integration

package integration

import (
	"testing"
)

// A manual dashboard "Test" probe reaches the provider for real and is
// operator-requested traffic, so it is metered: the Node dashboard's Test
// button travels through the normal /v1 lane and appears in usage there. The
// unattended model-health scheduler uses a separate probe context that still
// records nothing (#280); only the manual path is asserted here.
func TestManualModelTestProbeRecordsUsage(t *testing.T) {
	env, up := newProviderEnv(t)

	res := env.Post(t, "/api/models/test", map[string]string{"model": "ds/deepseek-chat"})
	if res.Status != 200 {
		t.Fatalf("probe status = %d, body %s", res.Status, truncate(res.Body))
	}

	// The probe still has to actually reach the upstream — a guard that
	// short-circuited before the request would pass this test while breaking
	// the Test button entirely.
	if up.Count() == 0 {
		t.Fatal("probe never reached the upstream, so the Test button is broken")
	}

	var history int
	if err := env.Repo.RawDB().QueryRowContext(
		t.Context(), `SELECT COUNT(*) FROM usageHistory`).Scan(&history); err != nil {
		t.Fatalf("count usageHistory: %v", err)
	}
	if history != 1 {
		t.Errorf("usageHistory rows after one manual probe = %d, want 1", history)
	}

	// The overview is keyed off byProvider; a manual test must show up there so
	// the provider it exercised appears on the Usage topology map.
	stats := env.Get(t, "/api/usage/stats?period=24h")
	var payload struct {
		ByProvider map[string]struct {
			Requests int `json:"requests"`
		} `json:"byProvider"`
	}
	stats.Decode(t, &payload)
	if got := payload.ByProvider["deepseek"].Requests; got != 1 {
		t.Errorf("byProvider[deepseek].requests = %d, want 1", got)
	}
}
