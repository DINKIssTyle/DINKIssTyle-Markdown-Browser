/*
 * Created by DINKIssTyle on 2026.
 * Copyright (C) 2026 DINKI'ssTyle. All rights reserved.
 */

package app

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	anthropicAPIVersion       = "2023-06-01"
	defaultAnthropicMaxTokens = 8192
	defaultAnthropicEndpoint  = "https://api.anthropic.com"
	defaultOMLXEndpoint       = "http://127.0.0.1:8000"
)

func normalizeAIProvider(provider string) string {
	switch strings.ToLower(strings.TrimSpace(provider)) {
	case "openai", "lmstudio", "anthropic", "omlx", "apple":
		return strings.ToLower(strings.TrimSpace(provider))
	default:
		return "openai"
	}
}

func defaultEndpointForAIProvider(provider string) string {
	switch strings.ToLower(strings.TrimSpace(provider)) {
	case "anthropic":
		return defaultAnthropicEndpoint
	case "omlx":
		return defaultOMLXEndpoint
	default:
		return ""
	}
}

func resolveAIEndpointBase(provider string, endpoint string) string {
	trimmed := strings.TrimSpace(endpoint)
	if trimmed == "" {
		trimmed = defaultEndpointForAIProvider(provider)
	}
	return normalizeAIEndpointBase(trimmed)
}

func hasHeaderKeyFold(headers map[string]string, target string) bool {
	for k := range headers {
		if strings.EqualFold(strings.TrimSpace(k), target) {
			return true
		}
	}
	return false
}

func cloneHeaders(headers map[string]string) map[string]string {
	copied := make(map[string]string, len(headers)+2)
	for k, v := range headers {
		copied[k] = v
	}
	return copied
}

// MakeAnthropicRequest sends a Messages API request to Anthropic (/v1/messages)
// with SSE streaming support and non-stream JSON fallback.
func (a *App) MakeAnthropicRequest(endpoint string, headers map[string]string, body string) (string, error) {
	ctx, cancel, requestID := a.beginAIRequest()
	defer cancel()
	defer a.finishAIRequest(requestID)

	base := resolveAIEndpointBase("anthropic", endpoint)
	if base == "" {
		return "", fmt.Errorf("Anthropic endpoint is required")
	}
	requestURL := strings.TrimRight(base, "/") + "/v1/messages"

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, requestURL, strings.NewReader(body))
	if err != nil {
		return "", err
	}
	for k, v := range headers {
		if strings.EqualFold(strings.TrimSpace(k), "authorization") {
			continue
		}
		setSafeHeader(req, k, v)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	if req.Header.Get("anthropic-version") == "" {
		req.Header.Set("anthropic-version", anthropicAPIVersion)
	}

	client := &http.Client{Timeout: 300 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return "", context.Canceled
		}
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("Anthropic error (%d): %s", resp.StatusCode, string(respBody))
	}

	if !isEventStreamResponse(resp) {
		respBody, err := io.ReadAll(resp.Body)
		if err != nil {
			return "", err
		}
		return parseAnthropicMessageResponse(respBody)
	}

	return a.readAnthropicAIStream(ctx, resp.Body)
}

func (a *App) readAnthropicAIStream(ctx context.Context, body io.Reader) (string, error) {
	var fullResponse strings.Builder
	reader := bufio.NewReader(body)
	var eventData []string

	processEvent := func(joined string) error {
		var raw map[string]any
		if err := json.Unmarshal([]byte(joined), &raw); err != nil {
			return nil
		}
		eventType, _ := raw["type"].(string)
		switch eventType {
		case "content_block_delta":
			delta, _ := raw["delta"].(map[string]any)
			if delta == nil {
				return nil
			}
			deltaType, _ := delta["type"].(string)
			switch deltaType {
			case "text_delta":
				if text, ok := delta["text"].(string); ok && text != "" {
					fullResponse.WriteString(text)
					a.emit("ai:delta", map[string]any{
						"kind": "message",
						"text": text,
					})
				}
			case "thinking_delta":
				a.emit("ai:delta", map[string]any{
					"kind": "reasoning",
				})
				a.emit("ai:reasoning", map[string]any{
					"text": "Thinking...",
				})
			}
		case "error":
			return fmt.Errorf("Anthropic stream error: %s", extractAnthropicErrorMessage(raw, joined))
		}
		return nil
	}

	for {
		line, err := reader.ReadString('\n')
		if err != nil && err != io.EOF {
			if errors.Is(err, context.Canceled) || ctx.Err() != nil {
				return "", context.Canceled
			}
			return "", err
		}

		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "data:") {
			data := strings.TrimSpace(strings.TrimPrefix(trimmed, "data:"))
			if data != "" {
				eventData = append(eventData, data)
			}
		} else if trimmed == "" && len(eventData) > 0 {
			if eventErr := processEvent(strings.Join(eventData, "\n")); eventErr != nil {
				return "", eventErr
			}
			eventData = nil
		}

		if err == io.EOF {
			if len(eventData) > 0 {
				if eventErr := processEvent(strings.Join(eventData, "\n")); eventErr != nil {
					return "", eventErr
				}
			}
			break
		}
	}

	if ctx.Err() != nil {
		return "", ctx.Err()
	}

	return fullResponse.String(), nil
}

func extractAnthropicErrorMessage(raw map[string]any, fallback string) string {
	if errObj, ok := raw["error"].(map[string]any); ok {
		if msg, ok := errObj["message"].(string); ok && strings.TrimSpace(msg) != "" {
			return strings.TrimSpace(msg)
		}
	}
	if msg, ok := raw["message"].(string); ok && strings.TrimSpace(msg) != "" {
		return strings.TrimSpace(msg)
	}
	return strings.TrimSpace(fallback)
}

func parseAnthropicMessageResponse(respBody []byte) (string, error) {
	var parsed struct {
		Type    string `json:"type"`
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return "", err
	}
	if parsed.Type == "error" && parsed.Error != nil && strings.TrimSpace(parsed.Error.Message) != "" {
		return "", fmt.Errorf("Anthropic error: %s", strings.TrimSpace(parsed.Error.Message))
	}

	var output strings.Builder
	for _, block := range parsed.Content {
		if block.Type == "" || block.Type == "text" {
			output.WriteString(block.Text)
		}
	}
	return output.String(), nil
}

func (a *App) requestAnthropicChat(ctx context.Context, ai TranslationAIConfig, systemPrompt string, userPrompt string, progressKind string, responseFormat map[string]string) (string, error) {
	base := resolveAIEndpointBase("anthropic", ai.Endpoint)
	if base == "" {
		return "", fmt.Errorf("Anthropic endpoint is required")
	}
	endpoint := strings.TrimRight(base, "/") + "/v1/messages"

	effectiveSystem := strings.TrimSpace(systemPrompt)
	if responseFormat != nil && strings.EqualFold(strings.TrimSpace(responseFormat["type"]), "json_object") {
		jsonRule := "Return strictly valid JSON only. Do not include Markdown code fences, commentary, or extra prose."
		if effectiveSystem != "" {
			effectiveSystem += "\n\n" + jsonRule
		} else {
			effectiveSystem = jsonRule
		}
	}

	payload := map[string]any{
		"model":      ai.Model,
		"max_tokens": defaultAnthropicMaxTokens,
		"messages": []map[string]string{
			{"role": "user", "content": userPrompt},
		},
		"stream": true,
	}
	if effectiveSystem != "" {
		payload["system"] = effectiveSystem
	}
	if ai.Temperature > 0 {
		payload["temperature"] = ai.Temperature
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	return a.doAnthropicChatStream(ctx, endpoint, ai.Key, body, 300*time.Second, progressKind)
}

func (a *App) doAnthropicChatStream(ctx context.Context, endpoint string, apiKey string, body []byte, timeout time.Duration, progressKind string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("anthropic-version", anthropicAPIVersion)
	if cleanKey := sanitizeHeaderValue(apiKey); cleanKey != "" {
		req.Header.Set("x-api-key", cleanKey)
	}

	client := &http.Client{Timeout: timeout}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(respBody))
	}

	if contentType := strings.ToLower(resp.Header.Get("Content-Type")); contentType != "" && !strings.Contains(contentType, "text/event-stream") {
		respBody, err := io.ReadAll(resp.Body)
		if err != nil {
			return "", err
		}
		return parseAnthropicMessageResponse(respBody)
	}

	var output strings.Builder
	reader := bufio.NewReader(resp.Body)
	var eventData []string

	processEvent := func(joined string) error {
		var raw map[string]any
		if err := json.Unmarshal([]byte(joined), &raw); err != nil {
			return nil
		}
		eventType, _ := raw["type"].(string)
		switch eventType {
		case "content_block_delta":
			delta, _ := raw["delta"].(map[string]any)
			if delta == nil {
				return nil
			}
			if deltaType, _ := delta["type"].(string); deltaType == "text_delta" {
				if next, ok := delta["text"].(string); ok && next != "" {
					output.WriteString(next)
					if progressKind != "" {
						a.emit("progress:delta", map[string]any{
							"kind": progressKind,
							"text": next,
						})
					}
				}
			}
		case "error":
			return fmt.Errorf("Anthropic stream error: %s", extractAnthropicErrorMessage(raw, joined))
		}
		return nil
	}

	for {
		line, err := reader.ReadString('\n')
		if err != nil && err != io.EOF {
			return "", err
		}
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "data:") {
			data := strings.TrimSpace(strings.TrimPrefix(trimmed, "data:"))
			if data != "" {
				eventData = append(eventData, data)
			}
		} else if trimmed == "" && len(eventData) > 0 {
			if eventErr := processEvent(strings.Join(eventData, "\n")); eventErr != nil {
				return "", eventErr
			}
			eventData = nil
		}
		if err == io.EOF {
			if len(eventData) > 0 {
				if eventErr := processEvent(strings.Join(eventData, "\n")); eventErr != nil {
					return "", eventErr
				}
			}
			break
		}
	}

	return output.String(), nil
}

func (a *App) requestOMLXChat(ctx context.Context, ai TranslationAIConfig, systemPrompt string, userPrompt string, progressKind string, responseFormat map[string]string) (string, error) {
	if strings.TrimSpace(ai.Endpoint) == "" {
		ai.Endpoint = defaultOMLXEndpoint
	}
	headers := map[string]string{}
	if cleanKey := sanitizeHeaderValue(ai.Key); cleanKey != "" {
		headers["Authorization"] = "Bearer " + cleanKey
	}
	a.ensureOMLXModelLoaded(ctx, ai.Endpoint, headers, ai.Model)
	return a.requestOpenAIChat(ctx, ai, systemPrompt, userPrompt, progressKind, responseFormat)
}

func (a *App) ensureOMLXModelLoaded(ctx context.Context, endpoint string, headers map[string]string, modelID string) {
	modelID = strings.TrimSpace(modelID)
	if modelID == "" {
		return
	}
	base := resolveAIEndpointBase("omlx", endpoint)
	if base == "" {
		return
	}
	respBody, err := fetchAIEndpointJSON(base, headers, []string{"/admin/api/models"})
	if err != nil {
		return
	}
	rawModels, err := extractRawModelEntries(respBody)
	if err != nil {
		return
	}
	foundUnloaded := false
	for _, raw := range rawModels {
		model, ok := normalizeAIModelInfo(raw)
		if !ok || model.ID != modelID {
			continue
		}
		if model.IsLoaded {
			return
		}
		foundUnloaded = true
		break
	}
	if !foundUnloaded {
		return
	}

	a.emit("ai:progress", map[string]any{
		"label":    "Loading Model",
		"progress": 15.0,
		"loading":  true,
	})

	loadURL := strings.TrimRight(base, "/") + "/admin/api/models/" + url.PathEscape(modelID) + "/load"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, loadURL, nil)
	if err != nil {
		return
	}
	for k, v := range headers {
		setSafeHeader(req, k, v)
	}
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 180 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	resp.Body.Close()

	a.emit("ai:progress", map[string]any{
		"label":    "Loading Model",
		"progress": 100.0,
		"loading":  true,
	})
}

func extractOMLXPromptProgress(raw map[string]any) (float64, bool) {
	prog, ok := raw["prompt_progress"].(map[string]any)
	if !ok || prog == nil {
		return 0, false
	}
	total, okTotal := anyFloat64(prog["total"])
	if !okTotal || total <= 0 {
		return 0, false
	}
	processed, _ := anyFloat64(prog["processed"])
	cache, _ := anyFloat64(prog["cache"])
	done := processed
	if done <= 0 && cache > 0 {
		done = cache
	}
	ratio := done / total
	if ratio < 0 {
		ratio = 0
	}
	if ratio > 1 {
		ratio = 1
	}
	return ratio, true
}

func anyFloat64(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	default:
		return 0, false
	}
}

func fetchAnthropicModelCatalog(endpoint string, headers map[string]string) ([]AIModelInfo, error) {
	base := resolveAIEndpointBase("anthropic", endpoint)
	if base == "" {
		return nil, fmt.Errorf("Anthropic endpoint is required")
	}

	reqHeaders := cloneHeaders(headers)
	for k := range reqHeaders {
		if strings.EqualFold(strings.TrimSpace(k), "authorization") {
			delete(reqHeaders, k)
		}
	}
	if !hasHeaderKeyFold(reqHeaders, "anthropic-version") {
		reqHeaders["anthropic-version"] = anthropicAPIVersion
	}

	respBody, err := fetchAIEndpointJSON(base, reqHeaders, []string{"/v1/models"})
	if err != nil {
		return nil, err
	}

	rawModels, err := extractRawModelEntries(respBody)
	if err != nil {
		return nil, err
	}

	models := make([]AIModelInfo, 0, len(rawModels))
	for _, raw := range rawModels {
		model, ok := normalizeAIModelInfo(raw)
		if !ok {
			continue
		}
		model.IsLoaded = false
		model.StateLabel = ""
		model.PrimaryLoadedInstance = ""
		models = append(models, model)
	}
	return models, nil
}

func fetchOMLXModelCatalog(endpoint string, headers map[string]string) ([]AIModelInfo, error) {
	base := resolveAIEndpointBase("omlx", endpoint)
	if base == "" {
		return nil, fmt.Errorf("oMLX endpoint is required")
	}

	if respBody, err := fetchAIEndpointJSON(base, headers, []string{"/admin/api/models"}); err == nil {
		if rawModels, parseErr := extractRawModelEntries(respBody); parseErr == nil {
			models := make([]AIModelInfo, 0, len(rawModels))
			for _, raw := range rawModels {
				model, ok := normalizeAIModelInfo(raw)
				if !ok {
					continue
				}
				if model.IsLoaded && strings.TrimSpace(model.PrimaryLoadedInstance) == "" {
					model.PrimaryLoadedInstance = model.ID
				}
				models = append(models, model)
			}
			return models, nil
		}
	}

	respBody, err := fetchAIEndpointJSON(base, headers, []string{"/v1/models"})
	if err != nil {
		return nil, err
	}

	rawModels, err := extractRawModelEntries(respBody)
	if err != nil {
		return nil, err
	}

	models := make([]AIModelInfo, 0, len(rawModels))
	for _, raw := range rawModels {
		model, ok := normalizeAIModelInfo(raw)
		if !ok {
			continue
		}
		if model.IsLoaded && strings.TrimSpace(model.PrimaryLoadedInstance) == "" {
			model.PrimaryLoadedInstance = model.ID
		}
		models = append(models, model)
	}
	return models, nil
}

func unloadOMLXModel(endpoint string, headers map[string]string, modelID string) error {
	modelID = strings.TrimSpace(modelID)
	if modelID == "" {
		return fmt.Errorf("instance_id is required")
	}

	base := resolveAIEndpointBase("omlx", endpoint)
	if base == "" {
		return fmt.Errorf("oMLX endpoint is required")
	}

	requestURL := strings.TrimRight(base, "/") + "/admin/api/models/" + url.PathEscape(modelID) + "/unload"
	req, err := http.NewRequest(http.MethodPost, requestURL, nil)
	if err != nil {
		return err
	}
	for k, v := range headers {
		setSafeHeader(req, k, v)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(respBody))
	}
	return nil
}

// GetAIModelCatalogForProvider fetches the model catalog using provider-specific endpoints and headers.
func (a *App) GetAIModelCatalogForProvider(provider string, endpoint string, headers map[string]string) ([]AIModelInfo, error) {
	switch normalizeAIProvider(provider) {
	case "anthropic":
		return fetchAnthropicModelCatalog(endpoint, headers)
	case "omlx":
		return fetchOMLXModelCatalog(endpoint, headers)
	default:
		return a.GetAIModelCatalog(endpoint, headers)
	}
}

// UnloadAIModelForProvider unloads a loaded model instance using provider-specific APIs.
func (a *App) UnloadAIModelForProvider(provider string, endpoint string, headers map[string]string, instanceID string) error {
	switch normalizeAIProvider(provider) {
	case "anthropic":
		return fmt.Errorf("unloading models is not supported for Anthropic cloud models")
	case "omlx":
		return unloadOMLXModel(endpoint, headers, instanceID)
	default:
		return a.UnloadAIModel(endpoint, headers, instanceID)
	}
}
