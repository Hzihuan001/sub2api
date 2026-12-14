//go:build unit

package service

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func seedanceVideoTestAccount() *Account {
	return &Account{ID: 10, Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Credentials: map[string]any{
		"api_key":             "video-secret",
		"base_url":            "https://direct-api.llmroute.cc",
		"openai_capabilities": []string{"seedance"},
		"model_mapping":       map[string]any{"seedance-2.0-720p": "seedance-2.0-720p"},
	}}
}

func TestForwardSeedanceVideoCreatePreservesPayloadAndCapturesBillingInputs(t *testing.T) {
	body := []byte(`{"model":"seedance-2.0-720p","prompt":"waves","duration":15,"ratio":"16:9","images":["https://example.com/a.png"]}`)
	upstream := &grokMediaContentUpstreamStub{response: grokMediaContentStatusResponse(`{"id":"video_1","status":"queued"}`)}
	svc := &OpenAIGatewayService{httpUpstream: upstream}
	c, w := grokMediaContentTestContext(http.MethodPost, "/v1/videos", nil)

	result, err := svc.ForwardSeedance(context.Background(), c, seedanceVideoTestAccount(), SeedanceVideoEndpointCreate, "", body)
	require.NoError(t, err)
	require.Equal(t, "seedance:video_1", result.ResponseID)
	require.Equal(t, "720p", result.VideoResolution)
	require.Equal(t, 15, result.VideoDurationSeconds)
	require.JSONEq(t, `{"id":"video_1","status":"queued"}`, w.Body.String())
	require.Equal(t, "https://direct-api.llmroute.cc/v1/videos", upstream.request.URL.String())
	require.Equal(t, "Bearer video-secret", upstream.request.Header.Get("Authorization"))
	forwarded, readErr := io.ReadAll(upstream.request.Body)
	require.NoError(t, readErr)
	require.Equal(t, "seedance-2.0-720p", gjson.GetBytes(forwarded, "model").String())
	require.Equal(t, "15", gjson.GetBytes(forwarded, "duration").Raw)
}

func TestForwardSeedanceVideoStatusPreservesDirectURLAndMarksOneVideo(t *testing.T) {
	body := `{"id":"video_1","model":"seedance-2.0-720p","status":"completed","progress":100,"url":"https://vod.example/video_1.mp4","expires_at":1797256800}`
	upstream := &grokMediaContentUpstreamStub{response: grokMediaContentStatusResponse(body)}
	svc := &OpenAIGatewayService{httpUpstream: upstream}
	c, w := grokMediaContentTestContext(http.MethodGet, "/v1/videos/video_1", nil)

	result, err := svc.ForwardSeedance(context.Background(), c, seedanceVideoTestAccount(), SeedanceVideoEndpointStatus, SeedanceTaskKey("video_1"), nil)
	require.NoError(t, err)
	require.Equal(t, 1, result.VideoCount)
	require.Equal(t, "https://vod.example/video_1.mp4", gjson.Get(w.Body.String(), "url").String())
	require.Equal(t, "https://direct-api.llmroute.cc/v1/videos/video_1", upstream.request.URL.String())
}

func TestForwardSeedanceVideoContentPasses307WithoutReadingVideo(t *testing.T) {
	upstream := &grokMediaContentUpstreamStub{response: &http.Response{
		StatusCode: http.StatusTemporaryRedirect,
		Header:     http.Header{"Location": []string{"https://vod.example/video_1.mp4"}},
		Body:       io.NopCloser(strings.NewReader("")),
	}}
	svc := &OpenAIGatewayService{httpUpstream: upstream}
	c, w := grokMediaContentTestContext(http.MethodGet, "/v1/videos/video_1/content", nil)

	result, err := svc.ForwardSeedance(context.Background(), c, seedanceVideoTestAccount(), SeedanceVideoEndpointContent, SeedanceTaskKey("video_1"), nil)
	require.NoError(t, err)
	require.Equal(t, http.StatusTemporaryRedirect, w.Code)
	require.Equal(t, "https://vod.example/video_1.mp4", w.Header().Get("Location"))
	require.Empty(t, w.Body.String())
	require.True(t, HTTPUpstreamRedirectsDisabled(upstream.request.Context()))
	require.Equal(t, "https://direct-api.llmroute.cc/v1/videos/video_1/content", upstream.request.URL.String())
	require.Equal(t, "*/*", upstream.request.Header.Get("Accept"))
	require.NotNil(t, result)
	require.Equal(t, 1, result.VideoCount, "a successful content redirect proves the video is available")
}

func TestParseSeedanceVideoRequestTracksImageFramesButNotAudioVideoReferences(t *testing.T) {
	info, err := ParseSeedanceVideoRequest([]byte(`{"model":"seedance-2.5-720p","prompt":"cut","images":["https://example.com/a.png"],"start_frame":"https://example.com/start.png","end_frame":"https://example.com/end.png","reference_videos":["https://example.com/ref.mp4"],"reference_audios":["https://example.com/ref.wav"]}`))
	require.NoError(t, err)
	require.ElementsMatch(t, []string{
		"https://example.com/a.png",
		"https://example.com/start.png",
		"https://example.com/end.png",
	}, info.InputImageURLs)
}

func TestParseSeedanceVideoRequestRequiresStringModel(t *testing.T) {
	_, err := ParseSeedanceVideoRequest([]byte(`{"model":12,"prompt":"cut"}`))
	require.Error(t, err)
}

func TestForwardSeedanceVideoContentRejectsInlineVideoBody(t *testing.T) {
	upstream := &grokMediaContentUpstreamStub{response: &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"video/mp4"}},
		Body:       io.NopCloser(strings.NewReader("video-bytes")),
	}}
	svc := &OpenAIGatewayService{httpUpstream: upstream}
	c, w := grokMediaContentTestContext(http.MethodGet, "/v1/videos/video_1/content", nil)

	_, err := svc.ForwardSeedance(context.Background(), c, seedanceVideoTestAccount(), SeedanceVideoEndpointContent, SeedanceTaskKey("video_1"), nil)
	require.Error(t, err)
	require.Empty(t, w.Body.String())
}
