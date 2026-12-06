package chat

import (
	"bytes"
	"encoding/json/jsontext"
	json "encoding/json/v2"
)

// reasoningOnlyErrorFrame is the payload appended (behind "data: ") when a turn
// finished having produced only reasoning and no content. Clients treat it as a
// stream error and can retry, which is the point: forwarding an empty
// completion left them with a blank answer and no reason to retry.
//
// Port of the Node fork's P1 (open-sse stream translator): identical message
// and code so behaviour matches the Next.js gateway.
var reasoningOnlyErrorFrame = []byte(`{"error":{"message":"Reasoning-only turn completed without content; stream aborted for client retry","type":"stream_disconnected","code":"stream_disconnected"}}`)

type reasoningGuardAction int

const (
	reasoningPass reasoningGuardAction = iota
	reasoningDrop
	reasoningReplace
)

// reasoningOnlyGuard watches an OpenAI-format SSE stream and rewrites a turn
// that spent its whole budget thinking. Providers such as DeepSeek emit
// `reasoning_content` deltas first and, when max_tokens runs out before any
// answer token, close the turn with finish_reason and an empty content field.
//
// The guard replaces that terminal chunk with an error frame plus [DONE], and
// suppresses whatever follows (some providers trail a usage-only chunk after
// the terminal). A turn that produced content, or a tool call, is passed
// through untouched.
type reasoningOnlyGuard struct {
	sawContent   bool
	sawToolCall  bool
	sawReasoning bool
	aborted      bool
}

// Observe classifies one SSE payload. The returned frame is only meaningful
// with reasoningReplace; the caller writes it followed by [DONE].
func (g *reasoningOnlyGuard) Observe(payload []byte) (reasoningGuardAction, []byte) {
	if g.aborted {
		return reasoningDrop, nil
	}
	trimmed := bytes.TrimSpace(payload)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		// [DONE] and comments pass through untouched.
		return reasoningPass, nil
	}

	var chunk struct {
		Choices []struct {
			Delta struct {
				Content          jsontext.Value `json:"content"`
				Reasoning        jsontext.Value `json:"reasoning"`
				ReasoningContent jsontext.Value `json:"reasoning_content"`
				Thinking         jsontext.Value `json:"thinking"`
				ToolCalls        jsontext.Value `json:"tool_calls"`
				FunctionCall     jsontext.Value `json:"function_call"`
			} `json:"delta"`
			Message struct {
				Content      jsontext.Value `json:"content"`
				ToolCalls    jsontext.Value `json:"tool_calls"`
				FunctionCall jsontext.Value `json:"function_call"`
			} `json:"message"`
			FinishReason *string `json:"finish_reason"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(payload, &chunk); err != nil {
		return reasoningPass, nil
	}

	terminal := false
	for _, choice := range chunk.Choices {
		if hasJSONValue(choice.Delta.Content) || hasJSONValue(choice.Message.Content) {
			g.sawContent = true
		}
		if hasJSONValue(choice.Delta.ToolCalls) || hasJSONValue(choice.Delta.FunctionCall) ||
			hasJSONValue(choice.Message.ToolCalls) || hasJSONValue(choice.Message.FunctionCall) {
			g.sawToolCall = true
		}
		if hasJSONValue(choice.Delta.Reasoning) || hasJSONValue(choice.Delta.ReasoningContent) ||
			hasJSONValue(choice.Delta.Thinking) {
			g.sawReasoning = true
		}
		if choice.FinishReason != nil && *choice.FinishReason != "" {
			terminal = true
		}
	}

	if terminal && !g.sawContent && !g.sawToolCall && g.sawReasoning {
		g.aborted = true
		return reasoningReplace, reasoningOnlyErrorFrame
	}
	return reasoningPass, nil
}

// hasJSONValue reports whether a raw JSON field carries something other than
// null, the empty string, or an empty array/object. Content may arrive as a
// string (OpenAI) or as an array of parts (some compatible providers), so both
// shapes count as content.
func hasJSONValue(raw jsontext.Value) bool {
	t := bytes.TrimSpace(raw)
	if len(t) == 0 {
		return false
	}
	switch string(t) {
	case "null", `""`, "[]", "{}":
		return false
	}
	return true
}
