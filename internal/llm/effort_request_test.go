// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package llm

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOpenAIChatRequestCarriesModelEffort(t *testing.T) {
	var body map[string]any
	server := newOpenAITestServer(nil, &body)
	defer server.Close()

	client := NewLLMClient(ResolvedEndpoint{
		URL:         server.URL + "/v1",
		Token:       "test-key",
		Model:       "gpt-test",
		Protocol:    ProtocolOpenAIChatCompletions,
		ModelEffort: "high",
		ExtraBody: map[string]any{
			"reasoning_effort": "low",
			"temperature":      0.2,
		},
	}, nil, nil)

	if _, err := client.CompletionsWithCtx(context.Background(), ChatRequest{
		Messages: []Message{{Role: "user", Content: "ping"}},
	}); err != nil {
		t.Fatalf("CompletionsWithCtx: %v", err)
	}
	if body["reasoning_effort"] != "high" {
		t.Errorf("reasoning_effort = %v, want high", body["reasoning_effort"])
	}
	if body["temperature"] != 0.2 {
		t.Errorf("temperature = %v, want the extra_body sibling preserved", body["temperature"])
	}
}

func TestOpenAIChatRequestOmitsEffortWhenUnset(t *testing.T) {
	var body map[string]any
	server := newOpenAITestServer(nil, &body)
	defer server.Close()

	client := NewLLMClient(ResolvedEndpoint{
		URL:      server.URL + "/v1",
		Token:    "test-key",
		Model:    "gpt-test",
		Protocol: ProtocolOpenAIChatCompletions,
		ExtraBody: map[string]any{
			"reasoning_effort": "low",
		},
	}, nil, nil)

	if _, err := client.CompletionsWithCtx(context.Background(), ChatRequest{
		Messages: []Message{{Role: "user", Content: "ping"}},
	}); err != nil {
		t.Fatalf("CompletionsWithCtx: %v", err)
	}
	if body["reasoning_effort"] != "low" {
		t.Errorf("reasoning_effort = %v, want the extra_body value", body["reasoning_effort"])
	}
}

func TestOpenAIResponsesRequestCarriesModelEffort(t *testing.T) {
	var body map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id":"resp_effort",
			"object":"response",
			"model":"gpt-5.4",
			"status":"completed",
			"output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"ok"}]}],
			"usage":{"input_tokens":1,"output_tokens":1,"total_tokens":2}
		}`))
	}))
	defer server.Close()

	client := NewLLMClient(ResolvedEndpoint{
		URL:         server.URL + "/v1",
		Token:       "test-key",
		Model:       "gpt-5.4",
		Protocol:    ProtocolOpenAIResponses,
		ModelEffort: "high",
		ExtraBody: map[string]any{
			"reasoning": map[string]any{"summary": "auto"},
		},
	}, nil, nil)

	if _, err := client.CompletionsWithCtx(context.Background(), ChatRequest{
		Messages: []Message{{Role: "user", Content: "ping"}},
	}); err != nil {
		t.Fatalf("CompletionsWithCtx: %v", err)
	}
	reasoning, ok := body["reasoning"].(map[string]any)
	if !ok {
		t.Fatalf("reasoning = %v, want an object", body["reasoning"])
	}
	if reasoning["effort"] != "high" {
		t.Errorf("reasoning.effort = %v, want high", reasoning["effort"])
	}
	if reasoning["summary"] != "auto" {
		t.Errorf("reasoning.summary = %v, want the extra_body sibling preserved", reasoning["summary"])
	}
}

func TestAnthropicRequestCarriesModelEffort(t *testing.T) {
	var body map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id":"msg_effort",
			"type":"message",
			"role":"assistant",
			"model":"claude-test",
			"content":[{"type":"text","text":"ok"}],
			"stop_reason":"end_turn",
			"usage":{"input_tokens":1,"output_tokens":1}
		}`))
	}))
	defer server.Close()

	client := NewLLMClient(ResolvedEndpoint{
		URL:         server.URL + "/v1/messages",
		Token:       "test-key",
		Model:       "claude-test",
		Protocol:    ProtocolAnthropic,
		ModelEffort: "high",
		ExtraBody: map[string]any{
			"output_config": map[string]any{
				"format": map[string]any{"type": "json_schema"},
			},
		},
	}, nil, nil)

	if _, err := client.CompletionsWithCtx(context.Background(), ChatRequest{
		Messages:  []Message{{Role: "user", Content: "ping"}},
		MaxTokens: 1024,
	}); err != nil {
		t.Fatalf("CompletionsWithCtx: %v", err)
	}
	outputConfig, ok := body["output_config"].(map[string]any)
	if !ok {
		t.Fatalf("output_config = %v, want an object", body["output_config"])
	}
	if outputConfig["effort"] != "high" {
		t.Errorf("output_config.effort = %v, want high", outputConfig["effort"])
	}
	if _, ok := outputConfig["format"]; !ok {
		t.Errorf("output_config.format was overwritten: %v", outputConfig)
	}
}
