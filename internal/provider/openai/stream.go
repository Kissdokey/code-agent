package openai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"codeagent.local/agent/internal/provider"
	"codeagent.local/agent/internal/session"
)

type streamAccumulator struct {
	content      strings.Builder
	toolCalls    map[int]*oaiToolCall
	finishReason string
}

func newStreamAccumulator() *streamAccumulator {
	return &streamAccumulator{toolCalls: map[int]*oaiToolCall{}}
}

func (a *streamAccumulator) addChunk(chunk chatCompletionChunk, onChunk func(provider.StreamChunk)) {
	if len(chunk.Choices) == 0 {
		return
	}
	ch := chunk.Choices[0]
	if ch.FinishReason != nil && *ch.FinishReason != "" {
		a.finishReason = *ch.FinishReason
	}
	delta := ch.Delta
	if delta.Content != "" {
		a.content.WriteString(delta.Content)
		if onChunk != nil {
			onChunk(provider.StreamChunk{ContentDelta: delta.Content})
		}
	}
	for _, tc := range delta.ToolCalls {
		slot := a.toolCalls[tc.Index]
		if slot == nil {
			slot = &oaiToolCall{Type: "function"}
			a.toolCalls[tc.Index] = slot
		}
		if tc.ID != "" {
			slot.ID = tc.ID
		}
		if tc.Function.Name != "" {
			slot.Function.Name = tc.Function.Name
		}
		if tc.Function.Arguments != "" {
			slot.Function.Arguments += tc.Function.Arguments
		}
		if onChunk != nil && (tc.Function.Name != "" || tc.Function.Arguments != "") {
			onChunk(provider.StreamChunk{
				ToolCallDeltas: []provider.ToolCallDelta{{
					Index:          tc.Index,
					ID:             tc.ID,
					Name:           tc.Function.Name,
					ArgumentsDelta: tc.Function.Arguments,
				}},
			})
		}
	}
}

func (a *streamAccumulator) toResponse() *provider.ChatResponse {
	calls := orderedToolCalls(a.toolCalls)
	finish := a.finishReason
	if finish == "" {
		if len(calls) > 0 {
			finish = "tool_calls"
		} else {
			finish = "stop"
		}
	}
	return &provider.ChatResponse{
		Message: session.Message{
			Role:      session.RoleAssistant,
			Content:   a.content.String(),
			ToolCalls: fromOAIToolCalls(calls),
		},
		FinishReason: finish,
	}
}

func orderedToolCalls(m map[int]*oaiToolCall) []oaiToolCall {
	if len(m) == 0 {
		return nil
	}
	max := 0
	for i := range m {
		if i > max {
			max = i
		}
	}
	out := make([]oaiToolCall, 0, len(m))
	for i := 0; i <= max; i++ {
		if tc, ok := m[i]; ok {
			out = append(out, *tc)
		}
	}
	return out
}

func (c *Client) doStream(ctx context.Context, body []byte, onChunk func(provider.StreamChunk)) (*provider.ChatResponse, error) {
	var lastErr error
	attempts := c.cfg.MaxRetries + 1
	for attempt := 0; attempt < attempts; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(time.Second):
			}
		}
		resp, err := c.post(ctx, body)
		if err != nil {
			lastErr = err
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if !isRetryable(err) {
				return nil, err
			}
			continue
		}
		result, err := c.readStream(resp, onChunk)
		if err != nil {
			lastErr = err
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if !isRetryable(err) {
				return nil, err
			}
			continue
		}
		return result, nil
	}
	return nil, lastErr
}

func (c *Client) post(ctx context.Context, body []byte) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint(), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)
	req.Header.Set("Accept", "text/event-stream")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("openai request: %w", err)
	}
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return resp, nil
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	msg := redactKey(string(b), c.cfg.APIKey)
	return nil, &statusError{code: resp.StatusCode, msg: msg}
}

func (c *Client) readStream(resp *http.Response, onChunk func(provider.StreamChunk)) (*provider.ChatResponse, error) {
	defer resp.Body.Close()
	acc := newStreamAccumulator()
	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, ":") {
			continue
		}
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		data := strings.TrimPrefix(line, "data: ")
		if data == "[DONE]" {
			break
		}
		var chunk chatCompletionChunk
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			return nil, fmt.Errorf("parse sse chunk: %w", err)
		}
		acc.addChunk(chunk, onChunk)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return acc.toResponse(), nil
}

func (c *Client) doNonStream(ctx context.Context, body []byte) (*provider.ChatResponse, error) {
	var lastErr error
	attempts := c.cfg.MaxRetries + 1
	for attempt := 0; attempt < attempts; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(time.Second):
			}
		}
		reqBody := body
		// ensure stream false
		var m map[string]any
		if err := json.Unmarshal(body, &m); err == nil {
			m["stream"] = false
			reqBody, _ = json.Marshal(m)
		}
		resp, err := c.postJSON(ctx, reqBody)
		if err != nil {
			lastErr = err
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if !isRetryable(err) {
				return nil, err
			}
			continue
		}
		result, err := parseNonStream(resp)
		if err != nil {
			lastErr = err
			continue
		}
		return result, nil
	}
	return nil, lastErr
}

func (c *Client) postJSON(ctx context.Context, body []byte) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint(), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("openai request: %w", err)
	}
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return resp, nil
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	msg := redactKey(string(b), c.cfg.APIKey)
	return nil, &statusError{code: resp.StatusCode, msg: msg}
}

func parseNonStream(resp *http.Response) (*provider.ChatResponse, error) {
	defer resp.Body.Close()
	var out chatCompletionResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	if len(out.Choices) == 0 {
		return nil, fmt.Errorf("openai: empty choices")
	}
	ch := out.Choices[0]
	return &provider.ChatResponse{
		Message: session.Message{
			Role:      session.RoleAssistant,
			Content:   ch.Message.Content,
			ToolCalls: fromOAIToolCalls(ch.Message.ToolCalls),
		},
		FinishReason: ch.FinishReason,
	}, nil
}
