package service

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/util/responseheaders"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

const (
	SeedanceEndpointCreate           GrokMediaEndpoint        = "seedance_create"
	SeedanceEndpointStatus           GrokMediaEndpoint        = "seedance_status"
	SeedanceEndpointDelete           GrokMediaEndpoint        = "seedance_delete"
	SeedanceVideoEndpointCreate      GrokMediaEndpoint        = "seedance_video_create"
	SeedanceVideoEndpointStatus      GrokMediaEndpoint        = "seedance_video_status"
	SeedanceVideoEndpointDelete      GrokMediaEndpoint        = "seedance_video_delete"
	SeedanceVideoEndpointContent     GrokMediaEndpoint        = "seedance_video_content"
	OpenAIEndpointCapabilitySeedance OpenAIEndpointCapability = "seedance"
)

func (e GrokMediaEndpoint) IsSeedance() bool {
	return e == SeedanceEndpointCreate || e == SeedanceEndpointStatus || e == SeedanceEndpointDelete ||
		e == SeedanceVideoEndpointCreate || e == SeedanceVideoEndpointStatus ||
		e == SeedanceVideoEndpointDelete || e == SeedanceVideoEndpointContent
}

func (e GrokMediaEndpoint) IsSeedanceVideo() bool {
	return e == SeedanceVideoEndpointCreate || e == SeedanceVideoEndpointStatus ||
		e == SeedanceVideoEndpointDelete || e == SeedanceVideoEndpointContent
}

func (e GrokMediaEndpoint) IsSeedanceStatus() bool {
	return e == SeedanceEndpointStatus || e == SeedanceVideoEndpointStatus
}

// IsSeedanceCompletion observes a finished asynchronous video job. The
// OpenAI-compatible content endpoint is a successful 3xx redirect only after
// the upstream has made the video available, so it is also a billable
// completion observation.
func (e GrokMediaEndpoint) IsSeedanceCompletion() bool {
	return e.IsSeedanceStatus() || e == SeedanceVideoEndpointContent
}

func (e GrokMediaEndpoint) IsSeedanceContent() bool {
	return e == SeedanceVideoEndpointContent
}

// SeedanceTaskKey isolates ownership and billing keys from other video providers.
func SeedanceTaskKey(id string) string { return "seedance:" + strings.TrimSpace(id) }

func ParseSeedanceRequest(body []byte) (GrokMediaRequestInfo, error) {
	var info GrokMediaRequestInfo
	if !gjson.ValidBytes(body) || !gjson.ParseBytes(body).IsObject() {
		return info, fmt.Errorf("request body must be a JSON object")
	}
	model := gjson.GetBytes(body, "model")
	if model.Type != gjson.String || strings.TrimSpace(model.String()) == "" {
		return info, fmt.Errorf("model is required")
	}
	content := gjson.GetBytes(body, "content")
	if !content.IsArray() || len(content.Array()) == 0 {
		return info, fmt.Errorf("content must be a non-empty array")
	}
	info.Model = strings.TrimSpace(model.String())
	var texts []string
	for _, item := range content.Array() {
		switch item.Get("type").String() {
		case "text":
			texts = append(texts, item.Get("text").String())
		case "image_url":
			info.InputImageURLs = append(info.InputImageURLs, item.Get("image_url.url").String())
		}
	}
	info.Prompt = strings.Join(texts, "\n")
	return info, nil
}

func buildSeedanceURL(base string, endpoint GrokMediaEndpoint, taskID string) (string, error) {
	base = strings.TrimRight(base, "/")
	// Accept an origin, a proxy prefix, or the full Ark API base.
	if !strings.HasSuffix(base, "/api/v3") && !strings.HasSuffix(base, "/v3") {
		base += "/api/v3"
	}
	base += "/contents/generations/tasks"
	if endpoint != SeedanceEndpointCreate {
		if err := validateUpstreamPathSegment("Seedance task ID", taskID); err != nil || strings.TrimSpace(taskID) == "" {
			return "", fmt.Errorf("invalid Seedance task ID")
		}
		base += "/" + taskID
	}
	return base, nil
}

func buildSeedanceVideoURL(base string, endpoint GrokMediaEndpoint, taskID string) (string, error) {
	base = strings.TrimRight(base, "/")
	if strings.HasSuffix(base, "/v1/videos") {
		// The account may already store the complete videos endpoint.
	} else if strings.HasSuffix(base, "/v1") {
		base += "/videos"
	} else {
		base += "/v1/videos"
	}
	if endpoint != SeedanceVideoEndpointCreate {
		if err := validateUpstreamPathSegment("Seedance video task ID", taskID); err != nil || strings.TrimSpace(taskID) == "" {
			return "", fmt.Errorf("invalid Seedance video task ID")
		}
		base += "/" + taskID
		if endpoint == SeedanceVideoEndpointContent {
			base += "/content"
		}
	}
	return base, nil
}

// ParseSeedanceVideoRequest extracts billing and routing fields without
// rewriting or filtering the user's payload. Upstream remains authoritative
// for model-specific validation and all reference-media limits.
func ParseSeedanceVideoRequest(body []byte) (GrokMediaRequestInfo, error) {
	var info GrokMediaRequestInfo
	if !gjson.ValidBytes(body) || !gjson.ParseBytes(body).IsObject() {
		return info, fmt.Errorf("request body must be a JSON object")
	}
	modelValue := gjson.GetBytes(body, "model")
	if modelValue.Type != gjson.String || strings.TrimSpace(modelValue.String()) == "" {
		return info, fmt.Errorf("model is required")
	}
	info.Model = strings.TrimSpace(modelValue.String())
	info.Prompt = strings.TrimSpace(gjson.GetBytes(body, "prompt").String())
	if duration := gjson.GetBytes(body, "duration"); duration.Exists() && duration.Type == gjson.Number {
		info.DurationSeconds = int(duration.Int())
	} else if seconds := gjson.GetBytes(body, "seconds"); seconds.Exists() && seconds.Type == gjson.Number {
		info.DurationSeconds = int(seconds.Int())
	}
	info.Resolution = strings.TrimSpace(gjson.GetBytes(body, "resolution").String())
	if info.Resolution == "" {
		info.Resolution = "720p"
	}
	info.AspectRatio = strings.TrimSpace(gjson.GetBytes(body, "ratio").String())
	if info.AspectRatio == "" {
		info.AspectRatio = strings.TrimSpace(gjson.GetBytes(body, "aspect_ratio").String())
	}
	info.Size = strings.TrimSpace(gjson.GetBytes(body, "size").String())
	// Only image references belong in the existing image moderation payload.
	// Video/audio references are forwarded untouched and must not be mislabeled
	// as images for the moderation service.
	for _, path := range []string{"images"} {
		for _, item := range gjson.GetBytes(body, path).Array() {
			if item.Type == gjson.String && strings.TrimSpace(item.String()) != "" {
				info.InputImageURLs = append(info.InputImageURLs, item.String())
			}
		}
	}
	for _, path := range []string{"start_frame", "end_frame"} {
		if value := strings.TrimSpace(gjson.GetBytes(body, path).String()); value != "" {
			info.InputImageURLs = append(info.InputImageURLs, value)
		}
	}
	return info, nil
}

// ForwardSeedance preserves the Ark protocol, including multimodal content and
// future fields. Only model is rewritten using the account's configured mapping.
func (s *OpenAIGatewayService) ForwardSeedance(ctx context.Context, c *gin.Context, account *Account, endpoint GrokMediaEndpoint, taskID string, body []byte) (*OpenAIForwardResult, error) {
	if account != nil && account.Platform == PlatformVideo {
		if err := account.ValidateVideoProtocolForEndpoint(endpoint); err != nil {
			return nil, err
		}
	}
	if !account.SupportsOpenAIEndpointCapability(OpenAIEndpointCapabilitySeedance) || !endpoint.IsSeedance() {
		return nil, fmt.Errorf("seedance requires an OpenAI or video API key account with a custom base URL")
	}
	if endpoint.IsSeedanceVideo() {
		return s.forwardSeedanceVideo(ctx, c, account, endpoint, taskID, body)
	}
	base, err := s.validateUpstreamBaseURL(account.GetCredential("base_url"))
	if err != nil {
		return nil, err
	}
	target, err := buildSeedanceURL(base, endpoint, strings.TrimPrefix(taskID, "seedance:"))
	if err != nil {
		return nil, err
	}
	model, upstreamModel := "", ""
	method := http.MethodGet
	switch endpoint {
	case SeedanceEndpointCreate:
		info, parseErr := ParseSeedanceRequest(body)
		if parseErr != nil {
			return nil, parseErr
		}
		model = info.Model
		upstreamModel = account.GetMappedModel(model)
		body, err = sjson.SetBytes(body, "model", upstreamModel)
		if err != nil {
			return nil, err
		}
		method = http.MethodPost
	case SeedanceEndpointDelete:
		method = http.MethodDelete
	}
	token := strings.TrimSpace(account.GetCredential("api_key"))
	if token == "" {
		return nil, fmt.Errorf("seedance account missing api_key")
	}
	started := time.Now()
	req, err := http.NewRequestWithContext(ctx, method, target, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	account.ApplyHeaderOverrides(req.Context(), req.Header)
	proxy := ""
	if account.ProxyID != nil && account.Proxy != nil {
		proxy = account.Proxy.URL()
	}
	resp, err := s.httpUpstream.Do(req, proxy, account.ID, account.Concurrency)
	SetOpsLatencyMs(c, OpsUpstreamLatencyMsKey, time.Since(started).Milliseconds())
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	responseBody, err := ReadUpstreamResponseBody(resp.Body, s.cfg, c, openAITooLargeError)
	if err != nil {
		return nil, err
	}
	// Do not retry ambiguous asynchronous creates: the upstream may already have
	// accepted a billable job. Preserve native error codes and response bodies.
	if resp.StatusCode >= 300 {
		writeGrokMediaResponse(c, resp, responseBody, s.responseHeaderFilter)
		return nil, fmt.Errorf("seedance upstream status %d", resp.StatusCode)
	}
	result := &OpenAIForwardResult{Model: model, BillingModel: model, UpstreamModel: upstreamModel, Duration: time.Since(started), ResponseHeaders: resp.Header.Clone()}
	if endpoint == SeedanceEndpointCreate {
		id := strings.TrimSpace(gjson.GetBytes(responseBody, "id").String())
		if id == "" {
			return nil, fmt.Errorf("seedance create response missing task ID")
		}
		result.ResponseID = SeedanceTaskKey(id)
	}
	if endpoint == SeedanceEndpointStatus {
		result.ResponseID = taskID
		result.UpstreamModel = gjson.GetBytes(responseBody, "model").String()
		if gjson.GetBytes(responseBody, "status").String() == "succeeded" {
			result.Usage.OutputTokens = max(0, int(gjson.GetBytes(responseBody, "usage.completion_tokens").Int()))
		}
	}
	writeGrokMediaResponse(c, resp, responseBody, s.responseHeaderFilter)
	return result, nil
}

func (s *OpenAIGatewayService) forwardSeedanceVideo(ctx context.Context, c *gin.Context, account *Account, endpoint GrokMediaEndpoint, taskID string, body []byte) (*OpenAIForwardResult, error) {
	base, err := s.validateUpstreamBaseURL(account.GetCredential("base_url"))
	if err != nil {
		return nil, err
	}
	upstreamTaskID := strings.TrimPrefix(taskID, "seedance:")
	target, err := buildSeedanceVideoURL(base, endpoint, upstreamTaskID)
	if err != nil {
		return nil, err
	}
	model, upstreamModel := "", ""
	videoResolution := ""
	videoDurationSeconds := 0
	method := http.MethodGet
	if endpoint == SeedanceVideoEndpointCreate {
		info, parseErr := ParseSeedanceVideoRequest(body)
		if parseErr != nil {
			return nil, parseErr
		}
		model = info.Model
		videoResolution = info.Resolution
		videoDurationSeconds = info.DurationSeconds
		upstreamModel = account.GetMappedModel(model)
		body, err = sjson.SetBytes(body, "model", upstreamModel)
		if err != nil {
			return nil, err
		}
		method = http.MethodPost
	} else if endpoint == SeedanceVideoEndpointDelete {
		method = http.MethodDelete
	}
	token := strings.TrimSpace(account.GetCredential("api_key"))
	if token == "" {
		return nil, fmt.Errorf("seedance account missing api_key")
	}
	started := time.Now()
	requestCtx := ctx
	if endpoint == SeedanceVideoEndpointContent {
		requestCtx = WithHTTPUpstreamRedirectsDisabled(ctx)
	}
	req, err := http.NewRequestWithContext(requestCtx, method, target, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	if endpoint == SeedanceVideoEndpointContent {
		req.Header.Set("Accept", "*/*")
	} else {
		req.Header.Set("Accept", "application/json")
	}
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/json")
	}
	account.ApplyHeaderOverrides(req.Context(), req.Header)
	proxy := ""
	if account.ProxyID != nil && account.Proxy != nil {
		proxy = account.Proxy.URL()
	}
	resp, err := s.httpUpstream.Do(req, proxy, account.ID, account.Concurrency)
	SetOpsLatencyMs(c, OpsUpstreamLatencyMsKey, time.Since(started).Milliseconds())
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	if endpoint == SeedanceVideoEndpointContent && resp.StatusCode >= 300 && resp.StatusCode < 400 {
		location := strings.TrimSpace(resp.Header.Get("Location"))
		if location == "" {
			return nil, fmt.Errorf("seedance video content upstream redirect missing location")
		}
		if s.responseHeaderFilter != nil {
			responseheaders.WriteFilteredHeaders(c.Writer.Header(), resp.Header, s.responseHeaderFilter)
		} else {
			for _, name := range []string{"Location", "Cache-Control", "Content-Type", "Content-Length", "Retry-After"} {
				if value := resp.Header.Get(name); value != "" {
					c.Header(name, value)
				}
			}
		}
		// Location is the contract of the content endpoint. Keep it even when
		// the general response-header filter is configured conservatively.
		c.Header("Location", location)
		c.Status(resp.StatusCode)
		// There is intentionally no response body. Force Gin to commit the
		// redirect status instead of letting the recorder/server default to 200.
		c.Writer.WriteHeaderNow()
		MarkResponseCommitted(c)
		return &OpenAIForwardResult{
			Model:                model,
			BillingModel:         model,
			UpstreamModel:        upstreamModel,
			ResponseID:           taskID,
			VideoCount:           1,
			VideoResolution:      videoResolution,
			VideoDurationSeconds: videoDurationSeconds,
			Duration:             time.Since(started),
			ResponseHeaders:      resp.Header.Clone(),
		}, nil
	}
	// A successful content response must be a redirect. Refuse a 200 MP4
	// response before reading its body so a misbehaving upstream can never make
	// the gateway buffer or relay the video bytes.
	if endpoint == SeedanceVideoEndpointContent && resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil, fmt.Errorf("seedance video content upstream returned video bytes instead of a redirect")
	}
	responseBody, err := ReadUpstreamResponseBody(resp.Body, s.cfg, c, openAITooLargeError)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 300 {
		writeGrokMediaResponse(c, resp, responseBody, s.responseHeaderFilter)
		return nil, fmt.Errorf("seedance video upstream status %d", resp.StatusCode)
	}
	if endpoint == SeedanceVideoEndpointContent {
		return nil, fmt.Errorf("seedance video content upstream did not return a redirect")
	}
	result := &OpenAIForwardResult{
		Model:                model,
		BillingModel:         model,
		UpstreamModel:        upstreamModel,
		ResponseID:           taskID,
		Duration:             time.Since(started),
		ResponseHeaders:      resp.Header.Clone(),
		VideoResolution:      videoResolution,
		VideoDurationSeconds: videoDurationSeconds,
	}
	if endpoint == SeedanceVideoEndpointCreate {
		id := strings.TrimSpace(gjson.GetBytes(responseBody, "id").String())
		if id == "" {
			id = strings.TrimSpace(gjson.GetBytes(responseBody, "task_id").String())
		}
		if id == "" {
			return nil, fmt.Errorf("seedance video create response missing task ID")
		}
		result.ResponseID = SeedanceTaskKey(id)
	} else if endpoint == SeedanceVideoEndpointStatus {
		result.UpstreamModel = strings.TrimSpace(gjson.GetBytes(responseBody, "model").String())
		status := strings.ToLower(strings.TrimSpace(gjson.GetBytes(responseBody, "status").String()))
		completed := status == "completed" || status == "succeeded"
		videoURL := strings.TrimSpace(gjson.GetBytes(responseBody, "url").String())
		if videoURL == "" {
			videoURL = strings.TrimSpace(gjson.GetBytes(responseBody, "video_url").String())
		}
		if videoURL == "" {
			videoURL = strings.TrimSpace(gjson.GetBytes(responseBody, "download_url").String())
		}
		if completed && videoURL != "" {
			result.VideoCount = 1
			result.VideoResolution = "720p"
			if duration := gjson.GetBytes(responseBody, "duration"); duration.Exists() && duration.Type == gjson.Number {
				result.VideoDurationSeconds = int(duration.Int())
			}
		}
	}
	writeGrokMediaResponse(c, resp, responseBody, s.responseHeaderFilter)
	return result, nil
}
