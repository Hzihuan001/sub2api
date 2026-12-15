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

func TestForwardSeedanceVideoStatusRewritesOnlyVideoOriginAndMarksOneVideo(t *testing.T) {
	body := `{"id":"video_1","model":"seedance-2.0-720p","status":"completed","progress":100,"url":"https://vod.llmroute.cc/v/v1.payload.signature.mp4?expires=123","download_url":"https://other.example/video_1.mp4","nested":{"video_url":"https://vod.llmroute.cc/v/v1.other.mp4"},"expires_at":1797256800}`
	upstream := &grokMediaContentUpstreamStub{response: grokMediaContentStatusResponse(body)}
	svc := &OpenAIGatewayService{httpUpstream: upstream}
	c, w := grokMediaContentTestContext(http.MethodGet, "/v1/videos/video_1", nil)

	result, err := svc.ForwardSeedance(context.Background(), c, seedanceVideoTestAccount(), SeedanceVideoEndpointStatus, SeedanceTaskKey("video_1"), nil)
	require.NoError(t, err)
	require.Equal(t, 1, result.VideoCount)
	require.Equal(t, "https://vod.moshu.cloud/v/v1.payload.signature.mp4?expires=123", gjson.Get(w.Body.String(), "url").String())
	require.Equal(t, "https://other.example/video_1.mp4", gjson.Get(w.Body.String(), "download_url").String())
	require.Equal(t, "https://vod.moshu.cloud/v/v1.other.mp4", gjson.Get(w.Body.String(), "nested.video_url").String())
	require.Equal(t, "https://direct-api.llmroute.cc/v1/videos/video_1", upstream.request.URL.String())
}

func TestForwardSeedanceVideoContentPasses307WithoutReadingVideo(t *testing.T) {
	upstream := &grokMediaContentUpstreamStub{response: &http.Response{
		StatusCode: http.StatusTemporaryRedirect,
		Header:     http.Header{"Location": []string{"https://vod.llmroute.cc/v/v1.payload.signature.mp4?download=1"}},
		Body:       io.NopCloser(strings.NewReader("")),
	}}
	svc := &OpenAIGatewayService{httpUpstream: upstream}
	c, w := grokMediaContentTestContext(http.MethodGet, "/v1/videos/video_1/content", nil)

	result, err := svc.ForwardSeedance(context.Background(), c, seedanceVideoTestAccount(), SeedanceVideoEndpointContent, SeedanceTaskKey("video_1"), nil)
	require.NoError(t, err)
	require.Equal(t, http.StatusTemporaryRedirect, w.Code)
	require.Equal(t, "https://vod.moshu.cloud/v/v1.payload.signature.mp4?download=1", w.Header().Get("Location"))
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

func TestForwardSeedanceVideoContentRedirectContract(t *testing.T) {
	const suffix = "/v/v1.a_b.S-1.mp4?x=%2B&x=2&dl=%2F#t=1"
	for _, code := range []int{301, 302, 303, 307, 308} {
		t.Run(http.StatusText(code), func(t *testing.T) {
			body := &unreadVideoBody{}
			upstream := &grokMediaContentUpstreamStub{response: &http.Response{
				StatusCode: code,
				Header:     http.Header{"Location": {"https://vod.llmroute.cc" + suffix}, "Content-Length": {"654"}, "Content-Type": {"text/html"}, "Set-Cookie": {"private=1"}, "Cache-Control": {"public"}},
				Body:       body,
			}}
			svc := &OpenAIGatewayService{httpUpstream: upstream}
			c, w := grokMediaContentTestContext(http.MethodGet, "/v1/videos/generations/video_1/content", nil)
			result, err := svc.ForwardSeedance(t.Context(), c, seedanceVideoTestAccount(), SeedanceVideoEndpointContent, SeedanceTaskKey("video_1"), nil)
			require.NoError(t, err)
			require.Equal(t, 1, result.VideoCount)
			require.Equal(t, http.StatusTemporaryRedirect, w.Code)
			require.Equal(t, "https://vod.moshu.cloud"+suffix, w.Header().Get("Location"))
			require.Equal(t, "private, no-store", w.Header().Get("Cache-Control"))
			require.Equal(t, "no-referrer", w.Header().Get("Referrer-Policy"))
			require.Empty(t, w.Header().Get("Content-Type"))
			require.Empty(t, w.Header().Get("Set-Cookie"))
			require.Empty(t, w.Body.Bytes())
			require.Zero(t, w.Result().ContentLength)
			require.True(t, IsResponseCommitted(c))
			require.True(t, HTTPUpstreamRedirectsDisabled(upstream.request.Context()))
			require.Len(t, upstream.requests, 1)
			require.True(t, body.closed)
			require.Zero(t, body.reads)
		})
	}
}

func TestForwardSeedanceVideoContentRejectsInlineVideoBodyAndInvalidRedirects(t *testing.T) {
	for _, tc := range []struct {
		status   int
		location string
	}{
		{200, ""}, {206, ""}, {304, "https://vod.llmroute.cc/v/a.mp4"}, {307, ""}, {307, "javascript:void(0)"}, {307, "https://vod.llmroute.cc@elsewhere.invalid/v/x.mp4"}, {500, ""},
	} {
		body := &unreadVideoBody{}
		upstream := &grokMediaContentUpstreamStub{response: &http.Response{
			StatusCode: tc.status,
			Header:     http.Header{"Content-Type": {"video/mp4"}, "Location": {tc.location}},
			Body:       body,
		}}
		svc := &OpenAIGatewayService{httpUpstream: upstream}
		c, w := grokMediaContentTestContext(http.MethodGet, "/v1/videos/video_1/content", nil)
		result, err := svc.ForwardSeedance(t.Context(), c, seedanceVideoTestAccount(), SeedanceVideoEndpointContent, SeedanceTaskKey("video_1"), nil)
		require.Error(t, err)
		require.Nil(t, result)
		require.Empty(t, w.Body.Bytes())
		require.False(t, IsResponseCommitted(c))
		require.True(t, body.closed)
		require.Zero(t, body.reads)
	}
}

func TestVideoTaskJSONGuards(t *testing.T) {
	for _, tc := range []struct {
		status int
		kind   string
		size   int64
	}{
		{200, "video/mp4", 0}, {200, "", 0}, {200, "text/plain", 0}, {200, "application/octet-stream", 0}, {200, "application/json", 3 << 20}, {302, "application/json", 0},
	} {
		body := &unreadVideoBody{}
		upstream := &grokMediaContentUpstreamStub{response: &http.Response{
			StatusCode: tc.status, Header: http.Header{"Content-Type": {tc.kind}}, Body: body, ContentLength: tc.size,
		}}
		svc := &OpenAIGatewayService{httpUpstream: upstream}
		c, w := grokMediaContentTestContext(http.MethodGet, "/v1/videos/video_1", nil)
		result, err := svc.ForwardSeedance(t.Context(), c, seedanceVideoTestAccount(), SeedanceVideoEndpointStatus, SeedanceTaskKey("video_1"), nil)
		require.Error(t, err)
		require.Nil(t, result)
		require.Empty(t, w.Body.Bytes())
		require.True(t, HTTPUpstreamRedirectsDisabled(upstream.request.Context()))
		require.True(t, body.closed)
		require.Zero(t, body.reads)
	}
	_, err := readVideoTaskJSON(grokMediaContentStatusResponse("invalid JSON"), nil)
	require.Error(t, err)
}

func TestVideoTaskOnlyBillsSuccessfulOutputLinks(t *testing.T) {
	for _, tc := range []struct {
		body  string
		count int
	}{
		{`{"status":"completed","url":"https://vod.llmroute.cc/v/x.mp4"}`, 1},
		{`{"status":"succeeded","data":[{"url":"https://vod.moshu.cloud/v/x.mp4"}]}`, 1},
		{`{"status":"completed","video":{"url":"https://vod.llmroute.cc/v/x.mp4"}}`, 1},
		{`{"status":"completed","content":{"video_url":"https://vod.llmroute.cc/v/x.mp4"}}`, 1},
		{`{"status":"completed","reference_videos":[{"url":"https://vod.llmroute.cc/v/ref.mp4"}]}`, 0},
		{`{"status":"completed","thumbnail_url":"https://vod.llmroute.cc/v/cover.jpg"}`, 0},
		{`{"status":"queued","url":"https://vod.llmroute.cc/v/x.mp4"}`, 0},
		{`{"status":"failed","url":"https://vod.llmroute.cc/v/x.mp4"}`, 0},
		{`{"status":"completed","url":true}`, 0},
	} {
		upstream := &grokMediaContentUpstreamStub{response: grokMediaContentStatusResponse(tc.body)}
		svc := &OpenAIGatewayService{httpUpstream: upstream}
		c, _ := grokMediaContentTestContext(http.MethodGet, "/v1/videos/video_1", nil)
		result, err := svc.ForwardSeedance(t.Context(), c, seedanceVideoTestAccount(), SeedanceVideoEndpointStatus, SeedanceTaskKey("video_1"), nil)
		require.NoError(t, err)
		require.Equal(t, tc.count, result.VideoCount, tc.body)
		require.Equal(t, tc.count == 1, IsGrokVideoStatusBillable([]byte(tc.body)), tc.body)
	}
}
