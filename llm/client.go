package llm

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"strings"
	"time"

	"texting-dojo/internal/debuglog"
)

type Client struct {
	BaseURL    string
	APIKey     string
	Model      string
	HTTPClient *http.Client
}

// CoachReplyMaxTokens caps coach hint and coach question generations high
// enough to avoid finish_reason="length" truncation while bounding runaway
// output.
const CoachReplyMaxTokens = 300

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Model       string        `json:"model"`
	Messages    []ChatMessage `json:"messages"`
	Temperature float64       `json:"temperature,omitempty"`
	MaxTokens   int           `json:"max_tokens,omitempty"`
	Stream      bool          `json:"stream"`
}

type ChatResponse struct {
	Choices []struct {
		Message struct {
			Role             string `json:"role"`
			Content          string `json:"content"`
			ReasoningContent string `json:"reasoning_content"`
			Reasoning        string `json:"reasoning"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

func NewClient(baseURL, apiKey, model string, timeout time.Duration) *Client {
	return &Client{
		BaseURL: baseURL,
		APIKey:  apiKey,
		Model:   model,
		HTTPClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *Client) HealthCheck() error {
	httpReq, err := http.NewRequest("GET", c.BaseURL+"/v1/models", nil)
	if err != nil {
		return fmt.Errorf("create health request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	if c.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.APIKey)
	}

	started := time.Now()
	debuglog.Printf("llm: health check started base=%s", c.BaseURL)
	resp, err := c.HTTPClient.Do(httpReq)
	if err != nil {
		debuglog.Printf("llm: health check failed base=%s duration=%s error=%v", c.BaseURL, time.Since(started).Round(time.Millisecond), err)
		return fmt.Errorf("LLM unreachable at %s: %w", c.BaseURL, err)
	}
	defer resp.Body.Close()
	debuglog.Printf("llm: health check response base=%s status=%d duration=%s", c.BaseURL, resp.StatusCode, time.Since(started).Round(time.Millisecond))

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("LLM health check failed (status %d): %s", resp.StatusCode, string(body))
	}

	return nil
}

func (c *Client) ChatCompletion(messages []ChatMessage, temperature float64, maxTokens int) (*ChatResponse, error) {
	requestBody, err := json.Marshal(ChatRequest{
		Model:       c.Model,
		Messages:    messages,
		Temperature: temperature,
		MaxTokens:   maxTokens,
		Stream:      false,
	})
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	// Local inference backends (LM Studio on a laptop, another dev's box on the
	// LAN) hiccup: the model swaps, a request reorders behind a long generation,
	// a proxy drops. Transient transport errors, 5xx and 429 are retried with
	// short backoff; 4xx other than 429 mean the request itself is wrong and
	// retrying would just repeat it.
	var response *ChatResponse
	started := time.Now()
	for attempt := 0; ; attempt++ {
		if attempt > 0 && attempt <= chatMaxRetries {
			delay := chatRetryDelay(attempt)
			debuglog.Printf("llm: chat retry attempt=%d/%d delay=%v model=%s", attempt, chatMaxRetries, delay.Round(time.Millisecond), c.Model)
			time.Sleep(delay)
		}

		response, err = c.sendChatCompletion(requestBody, temperature, maxTokens)
		if err == nil {
			break
		}

		var chatErr *chatError
		if !errors.As(err, &chatErr) || !chatErr.retryable || attempt >= chatMaxRetries {
			break
		}
	}
	duration := time.Since(started).Round(time.Millisecond)
	if response == nil {
		debuglog.Printf("llm: chat request failed model=%s duration=%s error=%v", c.Model, duration, err)
		return nil, err
	}
	return response, nil
}

// chatMaxRetries is the number of retries AFTER the first attempt.
const chatMaxRetries = 2

// chatRetryDelay returns the sleep before the given retry (1-based), with a
// 1-in-6 random jitter so concurrent callers spread out instead of thundering.
func chatRetryDelay(attempt int) time.Duration {
	base := time.Duration(attempt) * 750 * time.Millisecond
	if attempt > 2 {
		base = time.Duration(attempt) * 1200 * time.Millisecond
	}
	jitter := time.Duration(rand.Intn(250)) * time.Millisecond
	return base + jitter
}

// chatError marks HTTP-level LLM failures and whether they are worth
// retrying: transient transport errors, HTTP 5xx, and HTTP 429 are retryable;
// other statuses mean the request itself is wrong.
type chatError struct {
	status    int
	body      string
	retryable bool
}

func (e *chatError) Error() string {
	if e.status == 0 {
		return fmt.Sprintf("transport error: %s", e.body)
	}
	return fmt.Sprintf("API error (status %d): %s", e.status, e.body)
}

func (c *Client) sendChatCompletion(requestBody []byte, temperature float64, maxTokens int) (*ChatResponse, error) {
	httpReq, err := http.NewRequest("POST", c.BaseURL+"/v1/chat/completions", bytes.NewReader(requestBody))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	if c.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.APIKey)
	}

	started := time.Now()
	debuglog.Printf("llm: chat request started model=%s request_bytes=%d temperature=%.1f max_tokens=%d", c.Model, len(requestBody), temperature, maxTokens)
	resp, err := c.HTTPClient.Do(httpReq)
	if err != nil {
		debuglog.Printf("llm: chat request transport error model=%s duration=%s error=%v", c.Model, time.Since(started).Round(time.Millisecond), err)
		return nil, &chatError{body: err.Error(), retryable: true}
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	debuglog.Printf("llm: chat response model=%s status=%d duration=%s response_bytes=%d", c.Model, resp.StatusCode, time.Since(started).Round(time.Millisecond), len(respBody))
	if resp.StatusCode != http.StatusOK {
		retryable := resp.StatusCode >= 500 || resp.StatusCode == http.StatusTooManyRequests
		return nil, &chatError{status: resp.StatusCode, body: string(respBody), retryable: retryable}
	}

	var chatResp ChatResponse
	if err := json.Unmarshal(respBody, &chatResp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}
	finishReason := ""
	contentPreview := ""
	reasoningPreview := ""
	if len(chatResp.Choices) > 0 {
		finishReason = chatResp.Choices[0].FinishReason
		contentPreview = responsePreview(chatResp.Choices[0].Message.Content, 1000)
		reasoningPreview = responsePreview(chatResp.Choices[0].Message.ReasoningContent, 1000)
		if reasoningPreview == "" {
			reasoningPreview = responsePreview(chatResp.Choices[0].Message.Reasoning, 1000)
		}
	}
	debuglog.Printf("llm: chat response parsed model=%s choices=%d prompt_tokens=%d completion_tokens=%d finish_reason=%q content=%q reasoning=%q", c.Model, len(chatResp.Choices), chatResp.Usage.PromptTokens, chatResp.Usage.CompletionTokens, finishReason, contentPreview, reasoningPreview)

	return &chatResp, nil
}

// CallTelemetry captures the observable cost of one LLM call for flow_runs.
type CallTelemetry struct {
	Model            string
	PromptTokens     int
	CompletionTokens int
	// Truncated is true when the response was cut off by the token cap
	// (finish_reason="length"), regardless of whether the payload parsed.
	Truncated bool
}

// DefaultJSONMaxTokens is the completion cap for JSON payloads that do not set
// their own budget: memory extraction, debrief generation, and opening
// messages. 2048 tokens fits their longest payloads with headroom for
// reasoning models.
const DefaultJSONMaxTokens = 2048

// ChatCompletionJSON parses a JSON payload under the default token cap.
func (c *Client) ChatCompletionJSON(messages []ChatMessage, temperature float64) (map[string]any, error) {
	result, _, err := c.ChatCompletionJSONWithUsage(messages, temperature, DefaultJSONMaxTokens)
	return result, err
}

// ProcessTurnMaxTokens caps the unified analyze+reply generation. It must be
// generous enough for reasoning models to finish chain-of-thought AND emit
// the full JSON payload; the legacy two-call flow fit in 300, the merged
// single call does not.
const ProcessTurnMaxTokens = 2048

func (c *Client) ChatCompletionJSONWithMaxTokens(messages []ChatMessage, temperature float64, maxTokens int) (map[string]any, error) {
	result, _, err := c.ChatCompletionJSONWithUsage(messages, temperature, maxTokens)
	return result, err
}

// MaxJSONRetryTokens bounds the doubled cap used by the truncated-JSON retry.
// Higher than this, the payload is understood to be a runaway generation — a
// bigger budget would only make it run away longer.
const MaxJSONRetryTokens = 4096

// ChatCompletionJSONWithUsage parses the JSON payload and returns token usage
// telemetry alongside it so callers can record flow_runs rows.
//
// When the model reports finish_reason="length" and the payload does not
// parse, the call is retried once with a doubled token cap (bounded by
// MaxJSONRetryTokens): truncation is the most common cause of unparseable
// JSON from capped local models, and a re-roll at a higher cap usually
// completes the payload instead of reproducing the truncation.
func (c *Client) ChatCompletionJSONWithUsage(messages []ChatMessage, temperature float64, maxTokens int) (map[string]any, CallTelemetry, error) {
	resp, usage, err := c.completeJSON(messages, temperature, maxTokens)
	if err != nil && usage.Truncated && maxTokens > 0 && maxTokens*2 <= MaxJSONRetryTokens {
		retryCap := maxTokens * 2
		debuglog.Printf("llm: json payload truncated (finish_reason=length); retrying once with max_tokens=%d", retryCap)
		return c.completeJSON(messages, temperature, retryCap)
	}
	return resp, usage, err
}

func (c *Client) completeJSON(messages []ChatMessage, temperature float64, maxTokens int) (map[string]any, CallTelemetry, error) {
	resp, err := c.ChatCompletion(messages, temperature, maxTokens)
	if err != nil {
		return nil, CallTelemetry{}, err
	}
	if len(resp.Choices) == 0 {
		return nil, CallTelemetry{}, fmt.Errorf("no choices in response")
	}

	usage := CallTelemetry{
		Model:            c.Model,
		PromptTokens:     resp.Usage.PromptTokens,
		CompletionTokens: resp.Usage.CompletionTokens,
	}
	if strings.EqualFold(resp.Choices[0].FinishReason, "length") {
		usage.Truncated = true
	}

	choice := resp.Choices[0]
	if parsed, err := parseJSONObject(choice.Message.Content); err == nil {
		return parsed, usage, nil
	}
	// Reasoning models occasionally emit the final JSON only inside their
	// reasoning stream (or truncate content under pressure); try there before
	// giving up so a usable payload is not discarded.
	if choice.Message.ReasoningContent != "" {
		if parsed, err := parseJSONObject(choice.Message.ReasoningContent); err == nil {
			debuglog.Printf("llm: json recovered from reasoning_content field")
			return parsed, usage, nil
		}
	}
	if choice.Message.Reasoning != "" {
		if parsed, err := parseJSONObject(choice.Message.Reasoning); err == nil {
			debuglog.Printf("llm: json recovered from reasoning field")
			return parsed, usage, nil
		}
	}
	parsed, err := parseJSONObject(choice.Message.Content)
	return parsed, usage, err
}

// responsePreview truncates a raw response for debugging logs when the full
// content would be too long to log.
func responsePreview(content string, maxChars int) string {
	content = strings.TrimSpace(content)
	if len(content) <= maxChars {
		return content
	}
	return content[:maxChars] + "…"
}

// parseJSONObject accepts JSON returned either directly or inside one outer
// Markdown code fence. Local models commonly add ```json despite being asked
// for JSON only, so the fence must not make an otherwise valid response fail.
func parseJSONObject(content string) (map[string]any, error) {
	normalized := strings.TrimSpace(content)
	if strings.HasPrefix(normalized, "```") {
		firstNewline := strings.IndexByte(normalized, '\n')
		if firstNewline < 0 {
			return nil, fmt.Errorf("parse JSON response: incomplete Markdown code fence")
		}

		body := normalized[firstNewline+1:]
		closingFence := strings.LastIndex(body, "```")
		if closingFence < 0 {
			normalized = strings.TrimSpace(body)
			debuglog.Printf("llm: attempting JSON parse from an unclosed Markdown fence")
		} else {
			if strings.TrimSpace(body[closingFence+3:]) != "" {
				return nil, fmt.Errorf("parse JSON response: unexpected content after Markdown code fence")
			}
			normalized = strings.TrimSpace(body[:closingFence])
			debuglog.Printf("llm: normalized Markdown-fenced JSON response")
		}
	}

	var result map[string]any
	if err := json.Unmarshal([]byte(normalized), &result); err != nil {
		debuglog.Printf("llm: JSON parse failed response_chars=%d response_preview=%q", len(content), responsePreview(content, 1000))
		return nil, fmt.Errorf("parse JSON response: %w (response_chars=%d)", err, len(content))
	}
	if result == nil {
		return nil, fmt.Errorf("parse JSON response: expected an object")
	}
	return result, nil
}
