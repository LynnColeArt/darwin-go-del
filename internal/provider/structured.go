package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

type SchemaError struct {
	SchemaName string
	Reason     string
}

func (e *SchemaError) Error() string {
	if e.SchemaName == "" {
		return fmt.Sprintf("schema error: %s", e.Reason)
	}
	return fmt.Sprintf("schema error for %s: %s", e.SchemaName, e.Reason)
}

func (c *OpenAICompatClient) GenerateStructured(ctx context.Context, req StructuredRequest) (StructuredResponse, error) {
	textResponse, err := c.GenerateText(ctx, TextRequest{
		SystemPrompt:    req.SystemPrompt,
		Messages:        req.Messages,
		Model:           req.Model,
		Temperature:     req.Temperature,
		MaxOutputTokens: req.MaxOutputTokens,
		Timeout:         req.Timeout,
	})
	if err != nil {
		return StructuredResponse{}, err
	}

	parsed, rawJSON, err := parseStructuredJSON(req.SchemaName, textResponse.Content, req.StrictJSON)
	if err != nil {
		return StructuredResponse{}, err
	}
	if err := validateRequiredFields(req.SchemaName, parsed, req.RequiredFields); err != nil {
		return StructuredResponse{}, err
	}

	return StructuredResponse{
		RawText:         textResponse.Content,
		ParsedJSON:      parsed,
		Model:           textResponse.Model,
		FinishReason:    textResponse.FinishReason,
		RawRequestHash:  textResponse.RawRequestHash,
		RawResponseHash: textResponse.RawResponseHash,
		Usage:           textResponse.Usage,
		ParseStatus:     "validated",
		RequiredFields:  req.RequiredFields,
		SchemaName:      req.SchemaName,
		RawJSON:         rawJSON,
	}, nil
}

func parseStructuredJSON(schemaName, raw string, strict bool) (map[string]any, map[string]json.RawMessage, error) {
	candidates := jsonCandidates(strings.TrimSpace(raw), strict)
	for _, candidate := range candidates {
		parsed, rawJSON, err := decodeJSONObject(candidate)
		if err == nil {
			return parsed, rawJSON, nil
		}
	}
	return nil, nil, &SchemaError{
		SchemaName: schemaName,
		Reason:     "response did not contain a valid JSON object",
	}
}

func validateRequiredFields(schemaName string, parsed map[string]any, required []string) error {
	for _, field := range required {
		if _, ok := parsed[field]; !ok {
			return &SchemaError{
				SchemaName: schemaName,
				Reason:     fmt.Sprintf("missing required field %q", field),
			}
		}
	}
	return nil
}

func decodeJSONObject(candidate string) (map[string]any, map[string]json.RawMessage, error) {
	var parsed map[string]any
	if err := json.Unmarshal([]byte(candidate), &parsed); err != nil {
		return nil, nil, err
	}
	var rawJSON map[string]json.RawMessage
	if err := json.Unmarshal([]byte(candidate), &rawJSON); err != nil {
		return nil, nil, err
	}
	return parsed, rawJSON, nil
}

func jsonCandidates(raw string, strict bool) []string {
	if raw == "" {
		return nil
	}

	seen := make(map[string]struct{})
	var candidates []string
	add := func(candidate string) {
		candidate = strings.TrimSpace(candidate)
		if candidate == "" {
			return
		}
		if _, ok := seen[candidate]; ok {
			return
		}
		seen[candidate] = struct{}{}
		candidates = append(candidates, candidate)
	}

	add(raw)
	if fenced := extractFencedJSON(raw); fenced != "" {
		add(fenced)
	}
	if !strict {
		if balanced := extractBalancedJSONObject(raw); balanced != "" {
			add(balanced)
		}
	}
	return candidates
}

func extractFencedJSON(raw string) string {
	lines := strings.Split(raw, "\n")
	var inside bool
	var collected []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if !inside && (trimmed == "```json" || trimmed == "```JSON") {
			inside = true
			continue
		}
		if inside && trimmed == "```" {
			break
		}
		if inside {
			collected = append(collected, line)
		}
	}
	return strings.TrimSpace(strings.Join(collected, "\n"))
}

func extractBalancedJSONObject(raw string) string {
	start := -1
	depth := 0
	inString := false
	escaped := false

	for index, r := range raw {
		if escaped {
			escaped = false
			continue
		}
		if r == '\\' && inString {
			escaped = true
			continue
		}
		if r == '"' {
			inString = !inString
			continue
		}
		if inString {
			continue
		}
		switch r {
		case '{':
			if depth == 0 {
				start = index
			}
			depth++
		case '}':
			if depth == 0 {
				continue
			}
			depth--
			if depth == 0 && start >= 0 {
				return raw[start : index+1]
			}
		}
	}

	return ""
}
