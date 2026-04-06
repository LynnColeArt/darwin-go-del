package provider

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

type OpenAICompatClient struct {
	baseURL      string
	apiKey       string
	defaultModel string
	timeout      time.Duration
	maxRetries   int
	httpClient   *http.Client
	headers      map[string]string
}

type HTTPStatusError struct {
	StatusCode int
	Body       string
}

func (e *HTTPStatusError) Error() string {
	return fmt.Sprintf("provider returned HTTP %d", e.StatusCode)
}

type MalformedResponseError struct {
	Reason string
}

func (e *MalformedResponseError) Error() string {
	return fmt.Sprintf("malformed provider response: %s", e.Reason)
}

type chatCompletionRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Temperature float64   `json:"temperature,omitempty"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
}

type chatCompletionResponse struct {
	Model   string `json:"model"`
	Choices []struct {
		Message struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage Usage `json:"usage"`
}

func NewOpenAICompatClient(settings Settings) *OpenAICompatClient {
	timeout := settings.Timeout
	if timeout <= 0 {
		timeout = 60 * time.Second
	}
	maxRetries := settings.MaxRetries
	if maxRetries < 0 {
		maxRetries = 0
	}
	return &OpenAICompatClient{
		baseURL:      strings.TrimRight(settings.BaseURL, "/"),
		apiKey:       settings.APIKey,
		defaultModel: settings.DefaultModel,
		timeout:      timeout,
		maxRetries:   maxRetries,
		httpClient:   &http.Client{},
		headers:      settings.AdditionalHTTP,
	}
}

func (c *OpenAICompatClient) GenerateText(ctx context.Context, req TextRequest) (TextResponse, error) {
	model := req.Model
	if model == "" {
		model = c.defaultModel
	}
	body := chatCompletionRequest{
		Model:       model,
		Messages:    combineMessages(req.SystemPrompt, req.Messages),
		Temperature: req.Temperature,
		MaxTokens:   req.MaxOutputTokens,
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return TextResponse{}, err
	}
	requestHash := hashBytes(payload)

	timeout := req.Timeout
	if timeout <= 0 {
		timeout = c.timeout
	}

	var lastErr error
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		attemptCtx := ctx
		var cancel context.CancelFunc
		if timeout > 0 {
			attemptCtx, cancel = context.WithTimeout(ctx, timeout)
		}
		response, err := c.doGenerateText(attemptCtx, payload)
		if cancel != nil {
			cancel()
		}
		if err == nil {
			response.RawRequestHash = requestHash
			return response, nil
		}
		lastErr = err
		if attempt == c.maxRetries || !isRetryable(err) {
			break
		}
		time.Sleep(time.Duration(attempt+1) * 200 * time.Millisecond)
	}

	return TextResponse{}, lastErr
}

func (c *OpenAICompatClient) doGenerateText(ctx context.Context, payload []byte) (TextResponse, error) {
	endpoint := c.baseURL + "/chat/completions"
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return TextResponse{}, err
	}
	request.Header.Set("Content-Type", "application/json")
	if c.apiKey != "" {
		request.Header.Set("Authorization", "Bearer "+c.apiKey)
	}
	for key, value := range c.headers {
		request.Header.Set(key, value)
	}

	httpResponse, err := c.httpClient.Do(request)
	if err != nil {
		return TextResponse{}, err
	}
	defer httpResponse.Body.Close()

	responseBody, err := io.ReadAll(httpResponse.Body)
	if err != nil {
		return TextResponse{}, err
	}
	if httpResponse.StatusCode < 200 || httpResponse.StatusCode >= 300 {
		return TextResponse{}, &HTTPStatusError{
			StatusCode: httpResponse.StatusCode,
			Body:       string(responseBody),
		}
	}

	var decoded chatCompletionResponse
	if err := json.Unmarshal(responseBody, &decoded); err != nil {
		return TextResponse{}, &MalformedResponseError{Reason: err.Error()}
	}
	if len(decoded.Choices) == 0 {
		return TextResponse{}, &MalformedResponseError{Reason: "no choices returned"}
	}

	return TextResponse{
		Content:         decoded.Choices[0].Message.Content,
		Model:           decoded.Model,
		FinishReason:    decoded.Choices[0].FinishReason,
		RawResponseHash: hashBytes(responseBody),
		Usage:           decoded.Usage,
	}, nil
}

func combineMessages(systemPrompt string, messages []Message) []Message {
	combined := make([]Message, 0, len(messages)+1)
	if systemPrompt != "" {
		combined = append(combined, Message{
			Role:    "system",
			Content: systemPrompt,
		})
	}
	combined = append(combined, messages...)
	return combined
}

func isRetryable(err error) bool {
	var statusErr *HTTPStatusError
	if ok := errors.As(err, &statusErr); ok {
		return statusErr.StatusCode == http.StatusTooManyRequests ||
			statusErr.StatusCode == http.StatusRequestTimeout ||
			statusErr.StatusCode >= http.StatusInternalServerError
	}

	var netErr net.Error
	if ok := errors.As(err, &netErr); ok {
		return netErr.Timeout() || netErr.Temporary()
	}

	return false
}

func hashBytes(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
