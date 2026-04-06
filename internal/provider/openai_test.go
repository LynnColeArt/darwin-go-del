package provider

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestOpenAICompatClientGenerateText(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/chat/completions" {
			t.Fatalf("unexpected path: %s", request.URL.Path)
		}
		if got := request.Header.Get("Authorization"); got != "Bearer local-token" {
			t.Fatalf("unexpected auth header: %q", got)
		}

		var payload map[string]any
		if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if payload["model"] != "local-model" {
			t.Fatalf("expected local-model, got %#v", payload["model"])
		}

		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`{
			"model": "local-model",
			"choices": [
				{
					"message": {"role": "assistant", "content": "ready"},
					"finish_reason": "stop"
				}
			],
			"usage": {"prompt_tokens": 12, "completion_tokens": 3, "total_tokens": 15}
		}`))
	}))
	defer server.Close()

	client := NewOpenAICompatClient(Settings{
		BaseURL:      server.URL,
		APIKey:       "local-token",
		DefaultModel: "local-model",
		Timeout:      time.Second,
		MaxRetries:   1,
	})

	response, err := client.GenerateText(context.Background(), TextRequest{
		SystemPrompt: "Be concise.",
		Messages: []Message{
			{Role: "user", Content: "ping"},
		},
	})
	if err != nil {
		t.Fatalf("generate text: %v", err)
	}
	if response.Content != "ready" {
		t.Fatalf("expected ready, got %q", response.Content)
	}
	if response.RawRequestHash == "" {
		t.Fatalf("expected raw request hash to be populated")
	}
	if response.RawResponseHash == "" {
		t.Fatalf("expected raw response hash to be populated")
	}
	if response.Usage.TotalTokens != 15 {
		t.Fatalf("expected total_tokens 15, got %d", response.Usage.TotalTokens)
	}
}

func TestOpenAICompatClientRetriesTransientFailure(t *testing.T) {
	t.Parallel()

	var attempts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		current := attempts.Add(1)
		if current == 1 {
			http.Error(writer, "temporary", http.StatusInternalServerError)
			return
		}
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`{
			"model": "local-model",
			"choices": [
				{
					"message": {"role": "assistant", "content": "retry-success"},
					"finish_reason": "stop"
				}
			]
		}`))
	}))
	defer server.Close()

	client := NewOpenAICompatClient(Settings{
		BaseURL:      server.URL,
		DefaultModel: "local-model",
		Timeout:      time.Second,
		MaxRetries:   1,
	})

	response, err := client.GenerateText(context.Background(), TextRequest{
		Messages: []Message{{Role: "user", Content: "ping"}},
	})
	if err != nil {
		t.Fatalf("generate text with retry: %v", err)
	}
	if response.Content != "retry-success" {
		t.Fatalf("expected retry-success, got %q", response.Content)
	}
	if attempts.Load() != 2 {
		t.Fatalf("expected 2 attempts, got %d", attempts.Load())
	}
}

func TestOpenAICompatClientRejectsMalformedResponse(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`{"model":"local-model","choices":[]}`))
	}))
	defer server.Close()

	client := NewOpenAICompatClient(Settings{
		BaseURL:      server.URL,
		DefaultModel: "local-model",
		Timeout:      time.Second,
	})

	_, err := client.GenerateText(context.Background(), TextRequest{
		Messages: []Message{{Role: "user", Content: "ping"}},
	})
	if err == nil {
		t.Fatalf("expected malformed response error")
	}
	var malformedErr *MalformedResponseError
	if !errors.As(err, &malformedErr) {
		t.Fatalf("expected malformed response error, got %T", err)
	}
}

func TestOpenAICompatClientGenerateStructured(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		err := json.NewEncoder(writer).Encode(map[string]any{
			"model": "local-model",
			"choices": []map[string]any{
				{
					"message": map[string]any{
						"role":    "assistant",
						"content": "```json\n{\"problem_description\":\"Improve retry behavior\",\"implementation_suggestion\":\"Add bounded retries\"}\n```",
					},
					"finish_reason": "stop",
				},
			},
		})
		if err != nil {
			t.Fatalf("encode structured response: %v", err)
		}
	}))
	defer server.Close()

	client := NewOpenAICompatClient(Settings{
		BaseURL:      server.URL,
		DefaultModel: "local-model",
		Timeout:      time.Second,
	})

	response, err := client.GenerateStructured(context.Background(), StructuredRequest{
		SystemPrompt:   "Return JSON.",
		Messages:       []Message{{Role: "user", Content: "diagnose"}},
		SchemaName:     "diagnosis",
		RequiredFields: []string{"problem_description", "implementation_suggestion"},
		StrictJSON:     true,
	})
	if err != nil {
		t.Fatalf("generate structured: %v", err)
	}
	if response.ParseStatus != "validated" {
		t.Fatalf("expected validated parse status, got %q", response.ParseStatus)
	}
	if response.ParsedJSON["problem_description"] != "Improve retry behavior" {
		t.Fatalf("unexpected parsed problem_description: %#v", response.ParsedJSON["problem_description"])
	}
	if _, ok := response.RawJSON["implementation_suggestion"]; !ok {
		t.Fatalf("expected raw json for implementation_suggestion")
	}
}

func TestOpenAICompatClientGenerateStructuredMissingRequiredField(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		err := json.NewEncoder(writer).Encode(map[string]any{
			"model": "local-model",
			"choices": []map[string]any{
				{
					"message": map[string]any{
						"role":    "assistant",
						"content": "{\"problem_description\":\"Only one field\"}",
					},
					"finish_reason": "stop",
				},
			},
		})
		if err != nil {
			t.Fatalf("encode structured response: %v", err)
		}
	}))
	defer server.Close()

	client := NewOpenAICompatClient(Settings{
		BaseURL:      server.URL,
		DefaultModel: "local-model",
		Timeout:      time.Second,
	})

	_, err := client.GenerateStructured(context.Background(), StructuredRequest{
		SystemPrompt:   "Return JSON.",
		Messages:       []Message{{Role: "user", Content: "diagnose"}},
		SchemaName:     "diagnosis",
		RequiredFields: []string{"problem_description", "implementation_suggestion"},
		StrictJSON:     true,
	})
	if err == nil {
		t.Fatalf("expected schema error")
	}
	var schemaErr *SchemaError
	if !errors.As(err, &schemaErr) {
		t.Fatalf("expected schema error, got %T", err)
	}
}
