package chat

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// TestHandleStreamResponse_ReasoningOnlyTurnBecomesRetryableError drives the
// passthrough stream path end to end: the provider thinks until max_tokens runs
// out and closes the turn with no content. The client must see the retryable
// error frame and a clean [DONE], never the empty terminal chunk.
func TestHandleStreamResponse_ReasoningOnlyTurnBecomesRetryableError(t *testing.T) {
	h, cleanup := setupHandlerForForward(t)
	defer cleanup()

	upstream := strings.NewReader(
		"data: {\"choices\":[{\"delta\":{\"role\":\"assistant\"},\"finish_reason\":null}]}\n\n" +
			"data: {\"choices\":[{\"delta\":{\"reasoning_content\":\"Let me think about it\"},\"finish_reason\":null}]}\n\n" +
			"data: {\"choices\":[{\"delta\":{},\"finish_reason\":\"length\"}]}\n\n" +
			"data: {\"choices\":[],\"usage\":{\"prompt_tokens\":5,\"completion_tokens\":7}}\n\n" +
			"data: [DONE]\n\n")
	rec := httptest.NewRecorder()
	if err := h.handleStreamResponse(context.Background(), rec, upstream, false, time.Now(), &streamMetrics{}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	body := rec.Body.String()
	if !strings.Contains(body, `"code":"stream_disconnected"`) {
		t.Errorf("expected the retryable error frame, got:\n%s", body)
	}
	if strings.Contains(body, `"finish_reason":"length"`) {
		t.Errorf("the empty terminal chunk leaked to the client:\n%s", body)
	}
	if strings.Contains(body, `"usage"`) {
		t.Errorf("the trailing usage chunk should be suppressed:\n%s", body)
	}
	if !strings.HasSuffix(strings.TrimSpace(body), "data: [DONE]") {
		t.Errorf("expected the replacement to end with [DONE], got:\n%s", body)
	}
}

// A turn that produced an answer after thinking must pass through untouched.
func TestHandleStreamResponse_ReasoningThenContentPassesThrough(t *testing.T) {
	h, cleanup := setupHandlerForForward(t)
	defer cleanup()

	upstream := strings.NewReader(
		"data: {\"choices\":[{\"delta\":{\"reasoning_content\":\"think\"},\"finish_reason\":null}]}\n\n" +
			"data: {\"choices\":[{\"delta\":{\"content\":\"OK\"},\"finish_reason\":null}]}\n\n" +
			"data: {\"choices\":[{\"delta\":{},\"finish_reason\":\"stop\"}]}\n\n" +
			"data: [DONE]\n\n")
	rec := httptest.NewRecorder()
	if err := h.handleStreamResponse(context.Background(), rec, upstream, false, time.Now(), &streamMetrics{}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	body := rec.Body.String()
	if strings.Contains(body, "stream_disconnected") {
		t.Errorf("a served turn must not be rewritten:\n%s", body)
	}
	if !strings.Contains(body, `"content":"OK"`) || !strings.Contains(body, `"finish_reason":"stop"`) {
		t.Errorf("expected the original frames, got:\n%s", body)
	}
}
