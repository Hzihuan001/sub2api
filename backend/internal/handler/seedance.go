package handler

import (
	"context"
	"mime"
	"net/http"
	"strings"
	"time"

	middleware "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// SeedanceTasks exposes Ark's native asynchronous video task protocol.
func (h *OpenAIGatewayHandler) SeedanceTasks(c *gin.Context) {
	if c.Request.Method == http.MethodPost && c.GetHeader("Content-Type") != "" {
		mediaType, _, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
		if err != nil || mediaType != "application/json" {
			h.errorResponse(c, http.StatusUnsupportedMediaType, "invalid_request_error", "Seedance requires application/json")
			return
		}
	}
	key, ok := middleware.GetAPIKeyFromContext(c)
	if !ok || key.Group == nil || (key.Group.Platform != service.PlatformOpenAI && key.Group.Platform != service.PlatformVideo && key.Group.Platform != service.PlatformComposite) {
		h.errorResponse(c, http.StatusForbidden, "permission_error", "Seedance requires an OpenAI, video, or composite group")
		return
	}
	endpoint := service.SeedanceEndpointCreate
	setActualUpstreamEndpoint(c, EndpointSeedanceTasks)
	taskID := ""
	if c.Request.Method != http.MethodPost {
		taskID = service.SeedanceTaskKey(c.Param("task_id"))
		endpoint = service.SeedanceEndpointStatus
		if c.Request.Method == http.MethodDelete {
			endpoint = service.SeedanceEndpointDelete
		}
	}
	h.handleGrokMedia(c, endpoint, taskID)
}

// SeedanceVideos exposes the OpenAI-compatible Seedance video task protocol.
// The response body is relayed as JSON, while /content returns the upstream
// redirect so the generated MP4 never traverses this gateway.
func (h *OpenAIGatewayHandler) SeedanceVideos(c *gin.Context) {
	if c.Request.Method == http.MethodPost && c.GetHeader("Content-Type") != "" {
		mediaType, _, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
		if err != nil || mediaType != "application/json" {
			h.errorResponse(c, http.StatusUnsupportedMediaType, "invalid_request_error", "Seedance requires application/json")
			return
		}
	}
	endpoint := service.SeedanceVideoEndpointCreate
	taskID := ""
	if c.Request.Method == http.MethodGet || c.Request.Method == http.MethodDelete {
		taskID = service.SeedanceTaskKey(c.Param("request_id"))
		if c.Request.Method == http.MethodDelete {
			endpoint = service.SeedanceVideoEndpointDelete
		} else if strings.HasSuffix(c.FullPath(), "/content") ||
			(c.Request.URL != nil && strings.HasSuffix(c.Request.URL.Path, "/content")) {
			endpoint = service.SeedanceVideoEndpointContent
		} else {
			endpoint = service.SeedanceVideoEndpointStatus
		}
	}
	setActualUpstreamEndpoint(c, EndpointVideos)
	h.handleGrokMedia(c, endpoint, taskID)
}

// CompositeVideoLookup dispatches a model-less status/content lookup using
// the protocol that created the task. Composite groups cannot resolve a
// target platform from a GET body, so the durable task binding is authoritative
// for Seedance versus Grok.
func (h *OpenAIGatewayHandler) CompositeVideoLookup(c *gin.Context) {
	apiKey, keyOK := middleware.GetAPIKeyFromContext(c)
	subject, subjectOK := middleware.GetAuthSubjectFromContext(c)
	if keyOK && subjectOK && apiKey != nil && apiKey.Group != nil && h.gatewayService != nil {
		requestID := strings.TrimSpace(c.Param("request_id"))
		platform, err := h.gatewayService.ResolveMediaVideoRequestPlatform(
			c.Request.Context(), apiKey.GroupID, requestID, subject.UserID, apiKey.ID,
		)
		// Grok task IDs are stored as-is. OpenAI-compatible Seedance IDs use a
		// namespace prefix so their pending billing and ownership keys cannot
		// collide with Grok tasks. The public URL still contains the raw ID.
		if err != nil && requestID != "" {
			platform, err = h.gatewayService.ResolveMediaVideoRequestPlatform(
				c.Request.Context(), apiKey.GroupID, service.SeedanceTaskKey(requestID), subject.UserID, apiKey.ID,
			)
		}
		if err == nil && (platform == service.PlatformOpenAI || platform == service.PlatformVideo) {
			// The lookup URL has no model, so preserve the task's concrete
			// platform for the shared media handler and scheduler.
			c.Request = c.Request.WithContext(service.WithResolvedTargetPlatform(c.Request.Context(), platform))
			h.SeedanceVideos(c)
			return
		}
	}
	if strings.HasSuffix(c.FullPath(), "/content") ||
		(c.Request.URL != nil && strings.HasSuffix(c.Request.URL.Path, "/content")) {
		h.GrokVideoContent(c)
		return
	}
	h.GrokVideoStatus(c)
}

// Ark reports actual completion tokens. Never infer tokens from duration or use
// Grok's per-second video tariff. Repeated polls share the durable task dedup key.
func prepareSeedanceCompletionBilling(ctx context.Context, h *OpenAIGatewayHandler, key *service.APIKey, subject middleware.AuthSubject, taskID string, result *service.OpenAIForwardResult) *service.OpenAIForwardResult {
	if result == nil || (result.Usage.OutputTokens <= 0 && result.VideoCount <= 0) {
		return nil
	}
	pending, err := h.gatewayService.LoadGrokVideoPendingBilling(ctx, taskID, subject.UserID, key.ID)
	if err != nil || pending == nil {
		return nil
	}
	claimed, err := h.gatewayService.ClaimGrokVideoBilling(ctx, taskID, subject.UserID, key.ID)
	if err != nil || !claimed {
		return nil
	}
	merged := *result
	merged.Model = pending.Model
	merged.BillingModel = firstNonEmptyString(pending.BillingModel, pending.Model)
	merged.UpstreamModel = firstNonEmptyString(pending.UpstreamModel, result.UpstreamModel)
	if strings.TrimSpace(pending.VideoResolution) != "" {
		merged.VideoResolution = pending.VideoResolution
	}
	if merged.VideoDurationSeconds <= 0 {
		merged.VideoDurationSeconds = pending.VideoDurationSeconds
	}
	merged.RequestID = service.StableGrokVideoBillingRequestID(taskID)
	merged.ResponseID = taskID
	merged.Duration = service.GrokVideoE2EDuration(pending.CreatedAt, time.Now())
	return &merged
}
