package chat

import (
	"strings"
	"testing"
)

func TestReasoningOnlyGuardReplacesTerminalTurn(t *testing.T) {
	g := &reasoningOnlyGuard{}

	steps := []struct {
		name  string
		chunk string
		want  reasoningGuardAction
		frame string
	}{
		{"role only", `{"choices":[{"delta":{"role":"assistant"},"finish_reason":null}]}`, reasoningPass, ""},
		{"reasoning delta", `{"choices":[{"delta":{"reasoning_content":"Let me think"},"finish_reason":null}]}`, reasoningPass, ""},
		{"second reasoning delta", `{"choices":[{"delta":{"reasoning":" more"},"finish_reason":null}]}`, reasoningPass, ""},
		{"terminal with no content", `{"choices":[{"delta":{},"finish_reason":"length"}]}`, reasoningReplace, `"code":"stream_disconnected"`},
		{"trailing usage chunk is dropped", `{"choices":[],"usage":{"prompt_tokens":10,"completion_tokens":5}}`, reasoningDrop, ""},
		{"done is dropped", `[DONE]`, reasoningDrop, ""},
	}
	for _, step := range steps {
		action, frame := g.Observe([]byte(step.chunk))
		if action != step.want {
			t.Fatalf("%s: action = %v, want %v", step.name, action, step.want)
		}
		if step.frame != "" && !strings.Contains(string(frame), step.frame) {
			t.Errorf("%s: frame = %s, want it to contain %s", step.name, frame, step.frame)
		}
	}
	if !strings.Contains(string(reasoningOnlyErrorFrame), "Reasoning-only turn completed without content") {
		t.Errorf("error frame text changed: %s", reasoningOnlyErrorFrame)
	}
}

func TestReasoningOnlyGuardPassesTurnsWithAnAnswer(t *testing.T) {
	cases := []struct {
		name   string
		chunks []string
	}{
		{
			name: "reasoning then content",
			chunks: []string{
				`{"choices":[{"delta":{"reasoning_content":"think"}}]}`,
				`{"choices":[{"delta":{"content":"OK"},"finish_reason":null}]}`,
				`{"choices":[{"delta":{},"finish_reason":"stop"}]}`,
			},
		},
		{
			name: "content array",
			chunks: []string{
				`{"choices":[{"delta":{"content":[{"type":"text","text":"hi"}]}}]}`,
				`{"choices":[{"delta":{},"finish_reason":"stop"}]}`,
			},
		},
		{
			name: "tool call only",
			chunks: []string{
				`{"choices":[{"delta":{"reasoning_content":"plan"}}]}`,
				`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"call_1","function":{"name":"x","arguments":"{}"}}]}}]}`,
				`{"choices":[{"delta":{},"finish_reason":"tool_calls"}]}`,
			},
		},
		{
			name: "empty turn without reasoning stays as-is",
			chunks: []string{
				`{"choices":[{"delta":{},"finish_reason":"stop"}]}`,
			},
		},
		{
			name: "non-stream completion shape in message",
			chunks: []string{
				`{"choices":[{"message":{"content":"done"},"finish_reason":"stop"}]}`,
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := &reasoningOnlyGuard{}
			for i, chunk := range tc.chunks {
				if action, frame := g.Observe([]byte(chunk)); action != reasoningPass {
					t.Fatalf("chunk %d replaced the turn (action=%v, frame=%s)", i, action, frame)
				}
			}
		})
	}
}

func TestReasoningOnlyGuardIgnoresNonJSONPayloads(t *testing.T) {
	g := &reasoningOnlyGuard{}
	for _, payload := range []string{"", "  ", ":", "[DONE]", `not json`} {
		if action, _ := g.Observe([]byte(payload)); action != reasoningPass {
			t.Errorf("payload %q: action = %v, want pass", payload, action)
		}
	}
}
