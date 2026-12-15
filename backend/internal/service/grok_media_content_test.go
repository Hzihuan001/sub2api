//go:build unit

package service

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

type grokMediaContentUpstreamStub struct {
	request   *http.Request
	requests  []*http.Request
	response  *http.Response
	responses []*http.Response
}

func (s *grokMediaContentUpstreamStub) Do(req *http.Request, _ string, _ int64, _ int) (*http.Response, error) {
	s.request = req
	s.requests = append(s.requests, req)
	if len(s.responses) > 0 {
		resp := s.responses[0]
		s.responses = s.responses[1:]
		return resp, nil
	}
	return s.response, nil
}

func (s *grokMediaContentUpstreamStub) DoWithTLS(req *http.Request, proxyURL string, accountID int64, accountConcurrency int, _ *tlsfingerprint.Profile) (*http.Response, error) {
	return s.Do(req, proxyURL, accountID, accountConcurrency)
}

func grokMediaContentTestAccount() *Account {
	return &Account{
		ID:       9,
		Platform: PlatformGrok,
		Type:     AccountTypeAPIKey,
		Credentials: map[string]any{
			"api_key":  "upstream-key",
			"base_url": "https://relay.example/v1",
		},
	}
}

func grokMediaContentTestContext(method, target string, headers map[string]string) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(method, target, nil)
	for name, value := range headers {
		c.Request.Header.Set(name, value)
	}
	return c, recorder
}

func grokMediaContentStatusResponse(body string) *http.Response {
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

type unreadVideoBody struct {
	reads  int
	closed bool
}

func (b *unreadVideoBody) Read([]byte) (int, error) {
	b.reads++
	return 0, io.EOF
}

func (b *unreadVideoBody) Close() error {
	b.closed = true
	return nil
}

func TestForwardGrokMediaContentRefusesBinaryWithoutReading(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusPartialContent, http.StatusRequestedRangeNotSatisfiable} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			body := &unreadVideoBody{}
			upstream := &grokMediaContentUpstreamStub{responses: []*http.Response{
				grokMediaContentStatusResponse(`{"status":"completed"}`),
				{StatusCode: status, Header: http.Header{"Content-Type": {"video/mp4"}}, Body: body},
			}}
			svc := &OpenAIGatewayService{cfg: &config.Config{}, httpUpstream: upstream}
			c, w := grokMediaContentTestContext(http.MethodGet, "/v1/videos/task-1/content", map[string]string{"Range": "bytes=0-12"})
			result, err := svc.ForwardGrokMedia(t.Context(), c, grokMediaContentTestAccount(), GrokMediaEndpointVideoContent, "task-1", nil, "")
			require.Error(t, err)
			require.Nil(t, result)
			require.Empty(t, w.Body.Bytes())
			require.False(t, IsResponseCommitted(c))
			require.True(t, body.closed)
			require.Zero(t, body.reads)
			require.Len(t, upstream.requests, 2)
			require.True(t, HTTPUpstreamRedirectsDisabled(upstream.requests[1].Context()))
			require.Empty(t, upstream.requests[1].Header.Get("Range"))
		})
	}
}

func TestForwardGrokMediaContentRedirectsSignedURLWithoutFetching(t *testing.T) {
	for _, raw := range []string{"https://vidgen.x.ai/signed-token/xai-video-task-1.mp4", "https://vod.llmroute.cc/v/v1.abc.X_Y-z.mp4?d=1&x=a%2Bb", "https://vod.moshu.cloud/v/v1.b.mp4"} {
		upstream := &grokMediaContentUpstreamStub{response: grokMediaContentStatusResponse(`{"status":"done","video":{"duration":8,"url":"` + raw + `"}}`)}
		svc := &OpenAIGatewayService{cfg: &config.Config{}, httpUpstream: upstream}
		c, w := grokMediaContentTestContext(http.MethodGet, "/v1/videos/task-1/content", nil)
		result, err := svc.ForwardGrokMedia(t.Context(), c, grokMediaContentTestAccount(), GrokMediaEndpointVideoContent, "task-1", nil, "")
		require.NoError(t, err)
		require.Equal(t, http.StatusTemporaryRedirect, w.Code)
		require.Equal(t, strings.Replace(raw, "vod.llmroute.cc", "vod.moshu.cloud", 1), w.Header().Get("Location"))
		require.Empty(t, w.Body.Bytes())
		require.Len(t, upstream.requests, 1)
		require.Equal(t, "https://relay.example/v1/videos/task-1", upstream.request.URL.String())
		require.True(t, HTTPUpstreamRedirectsDisabled(upstream.request.Context()))
		require.Equal(t, 1, result.VideoCount)
		require.Equal(t, 8, result.VideoDurationSeconds)
	}
}

func TestForwardGrokMediaContentUsesAuthenticatedRelayForRedirectOnly(t *testing.T) {
	for _, raw := range []string{"/v1/videos/task-1/content", "https://relay.example/v1/videos/task-1/content", "/v1/videos/generations/task-1/content", "/videos/edits/task-1/content", "/videos/extensions/task-1/content"} {
		body := &unreadVideoBody{}
		upstream := &grokMediaContentUpstreamStub{responses: []*http.Response{
			grokMediaContentStatusResponse(`{"status":"done","video":{"url":"` + raw + `"}}`),
			{StatusCode: http.StatusSeeOther, Header: http.Header{"Location": {"https://vod.llmroute.cc/v/v1.x.mp4?sig=s%2Fz"}}, Body: body},
		}}
		svc := &OpenAIGatewayService{cfg: &config.Config{}, httpUpstream: upstream}
		c, w := grokMediaContentTestContext(http.MethodGet, "/v1/videos/generations/task-1/content", nil)
		result, err := svc.ForwardGrokMedia(t.Context(), c, grokMediaContentTestAccount(), GrokMediaEndpointVideoContent, "task-1", nil, "")
		require.NoError(t, err)
		require.Equal(t, http.StatusTemporaryRedirect, w.Code)
		require.Equal(t, "https://vod.moshu.cloud/v/v1.x.mp4?sig=s%2Fz", w.Header().Get("Location"))
		require.Equal(t, "private, no-store", w.Header().Get("Cache-Control"))
		require.Equal(t, "no-referrer", w.Header().Get("Referrer-Policy"))
		require.Empty(t, w.Body.Bytes())
		require.True(t, body.closed)
		require.Zero(t, body.reads)
		require.Len(t, upstream.requests, 2)
		require.True(t, HTTPUpstreamRedirectsDisabled(upstream.requests[1].Context()))
		require.Equal(t, "https://relay.example/v1/videos/task-1/content", upstream.requests[1].URL.String())
		require.Equal(t, "Bearer upstream-key", upstream.requests[1].Header.Get("Authorization"))
		require.Equal(t, 1, result.VideoCount)
	}
}

func TestForwardGrokVideoStatusUsesPublicEdgeURL(t *testing.T) {
	upstream := &grokMediaContentUpstreamStub{response: grokMediaContentStatusResponse(`{"status":"done","video":{"duration":8,"url":"https://vod.llmroute.cc/v/v1.abc.X_Y-z.mp4?x=1&k=2"}}`)}
	svc := &OpenAIGatewayService{cfg: &config.Config{}, httpUpstream: upstream}
	c, w := grokMediaContentTestContext(http.MethodGet, "/v1/videos/task-1", nil)
	result, err := svc.ForwardGrokMedia(t.Context(), c, grokMediaContentTestAccount(), GrokMediaEndpointVideoStatus, "task-1", nil, "")
	require.NoError(t, err)
	require.Equal(t, "https://vod.moshu.cloud/v/v1.abc.X_Y-z.mp4?x=1&k=2", gjson.GetBytes(w.Body.Bytes(), "video.url").String())
	require.True(t, HTTPUpstreamRedirectsDisabled(upstream.request.Context()))
	require.Equal(t, 1, result.VideoCount)
}

func TestGrokVideoAdminPreviewDoesNotDownload(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusFound} {
		body := &unreadVideoBody{}
		upstream := &grokMediaContentUpstreamStub{response: &http.Response{StatusCode: status, Header: http.Header{"Location": {"https://vod.llmroute.cc/v/test.mp4"}}, Body: body}}
		svc := &AccountTestService{cfg: &config.Config{}, httpUpstream: upstream}
		c, w := grokMediaContentTestContext(http.MethodPost, "/api/v1/admin/accounts/9/test", nil)
		err := svc.emitGrokVideoResult(c, t.Context(), grokMediaContentTestAccount(), "test-token", "task-1", []byte("{}"))
		if status == http.StatusFound {
			require.NoError(t, err)
			require.Contains(t, w.Body.String(), "https://vod.moshu.cloud/v/test.mp4")
		} else {
			require.Error(t, err)
		}
		require.True(t, HTTPUpstreamRedirectsDisabled(upstream.request.Context()))
		require.True(t, body.closed)
		require.Zero(t, body.reads)
		require.NotContains(t, w.Body.String(), "base64")
	}
}

func TestForwardGrokMediaContentRejectsUntrustedSignedURL(t *testing.T) {
	upstream := &grokMediaContentUpstreamStub{
		responses: []*http.Response{
			grokMediaContentStatusResponse(`{"status":"done","video":{"url":"http://169.` + `254.169.254/latest/meta-data"}}`),
		},
	}
	svc := &OpenAIGatewayService{cfg: &config.Config{}, httpUpstream: upstream}
	c, _ := grokMediaContentTestContext(http.MethodGet, "https://api.example/v1/videos/task-1/content", nil)

	_, err := svc.ForwardGrokMedia(
		context.Background(), c, grokMediaContentTestAccount(),
		GrokMediaEndpointVideoContent, "task-1", nil, "",
	)

	require.ErrorContains(t, err, "unsupported video content URL")
	require.Len(t, upstream.requests, 1)
}

func TestGrokMediaSignedVideoContentURLRejectsDeceptiveOrigins(t *testing.T) {
	for _, rawURL := range []string{
		"https://vidgen.x.ai.attacker.invalid/video.mp4",
		"https://vidgen.x.ai" + "@attacker.invalid/video.mp4",
		"https://vidgen.x.ai:444/video.mp4",
		"http://vidgen.x.ai/video.mp4",
	} {
		t.Run(rawURL, func(t *testing.T) {
			_, err := grokMediaSignedVideoContentURL([]byte(`{"video":{"url":"`+rawURL+`"}}`), "task-1")
			require.ErrorContains(t, err, "unsupported video content URL")
		})
	}
}

func TestGrokMediaSignedVideoContentURLRejectsDifferentRelayTask(t *testing.T) {
	_, err := grokMediaSignedVideoContentURL(
		[]byte(`{"video":{"url":"/v1/videos/task-2/content"}}`),
		"task-1",
	)

	require.ErrorContains(t, err, "unsupported video content URL")
}

func TestForwardGrokVideoStatusRewritesOnlyProtectedContentURL(t *testing.T) {
	statusBody := `{"id":"task-1","status":"completed","url":"https://relay.example/v1/videos/task-1/content","download_url":"/v1/videos/task-1/content","video_url":"https://vidgen.x.ai/task-1.mp4","counter":9007199254740993}`
	upstream := &grokMediaContentUpstreamStub{
		response: &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(statusBody)),
		},
	}
	svc := &OpenAIGatewayService{cfg: &config.Config{}, httpUpstream: upstream}
	c, recorder := grokMediaContentTestContext(http.MethodGet, "https://api.example/v1/videos/task-1", map[string]string{
		"X-Forwarded-Host":  "malicious.invalid",
		"X-Forwarded-Proto": "https",
	})

	_, err := svc.ForwardGrokMedia(
		context.Background(), c, grokMediaContentTestAccount(),
		GrokMediaEndpointVideoStatus, "task-1", nil, "",
	)

	require.NoError(t, err)
	require.Equal(t, http.StatusOK, recorder.Code)
	require.Equal(t, "/v1/videos/task-1/content", gjson.Get(recorder.Body.String(), "url").String())
	require.Equal(t, "/v1/videos/task-1/content", gjson.Get(recorder.Body.String(), "download_url").String())
	require.Equal(t, "https://vidgen.x.ai/task-1.mp4", gjson.Get(recorder.Body.String(), "video_url").String())
	require.Equal(t, "9007199254740993", gjson.Get(recorder.Body.String(), "counter").String())
	require.NotContains(t, recorder.Body.String(), "malicious.invalid")
}

func TestRewriteGrokMediaVideoContentURLsPreservesOtherIDsAndHandlesNestedEscapedID(t *testing.T) {
	body := []byte(`{"nested":[{"url":"https://relay.example/v1/videos/task%2Fone/content"},{"url":"https://relay.example/v1/videos/task-two/content"}]}`)

	rewritten := rewriteGrokMediaVideoContentURLs(body, "task/one", "/v1/videos/task%2Fone/content")

	require.Equal(t, "/v1/videos/task%2Fone/content", gjson.GetBytes(rewritten, "nested.0.url").String())
	require.Equal(t, "https://relay.example/v1/videos/task-two/content", gjson.GetBytes(rewritten, "nested.1.url").String())
}

func TestRewriteGrokMediaVideoContentURLsRewritesSignedVideoURL(t *testing.T) {
	body := []byte(`{"status":"done","video":{"url":"https://vidgen.x.ai/signed-token/xai-video-request-1.mp4","duration":8}}`)

	rewritten := rewriteGrokMediaVideoContentURLs(body, "request-1", "/v1/videos/request-1/content")

	require.Equal(t, "/v1/videos/request-1/content", gjson.GetBytes(rewritten, "video.url").String())
	require.Equal(t, "8", gjson.GetBytes(rewritten, "video.duration").String())
	require.Equal(t, "done", gjson.GetBytes(rewritten, "status").String())
}
