package provider

import (
	"context"
	"encoding/json"
	"time"
)

type Client interface {
	GenerateText(ctx context.Context, req TextRequest) (TextResponse, error)
	GenerateStructured(ctx context.Context, req StructuredRequest) (StructuredResponse, error)
}

type Settings struct {
	BaseURL        string
	APIKey         string
	DefaultModel   string
	Timeout        time.Duration
	MaxRetries     int
	AdditionalHTTP map[string]string
}

type TextRequest struct {
	SystemPrompt    string
	Messages        []Message
	Model           string
	Temperature     float64
	MaxOutputTokens int
	Timeout         time.Duration
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

type TextResponse struct {
	Content         string `json:"content"`
	Model           string `json:"model"`
	FinishReason    string `json:"finish_reason"`
	RawRequestHash  string `json:"raw_request_hash"`
	RawResponseHash string `json:"raw_response_hash"`
	Usage           Usage  `json:"usage"`
}

type StructuredRequest struct {
	SystemPrompt    string
	Messages        []Message
	Model           string
	Temperature     float64
	MaxOutputTokens int
	Timeout         time.Duration
	SchemaName      string
	RequiredFields  []string
	StrictJSON      bool
}

type StructuredResponse struct {
	RawText         string                     `json:"raw_text"`
	ParsedJSON      map[string]any             `json:"parsed_json"`
	Model           string                     `json:"model"`
	FinishReason    string                     `json:"finish_reason"`
	RawRequestHash  string                     `json:"raw_request_hash"`
	RawResponseHash string                     `json:"raw_response_hash"`
	Usage           Usage                      `json:"usage"`
	ParseStatus     string                     `json:"parse_status"`
	RequiredFields  []string                   `json:"required_fields,omitempty"`
	SchemaName      string                     `json:"schema_name,omitempty"`
	RawJSON         map[string]json.RawMessage `json:"raw_json,omitempty"`
}
