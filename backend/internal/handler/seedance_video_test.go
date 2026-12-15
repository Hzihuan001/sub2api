//go:build unit

package handler

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	middleware "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestSeedanceVideoPlatformEdgeDelivery(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const (
		suffix      = "/v/v1.pay_load.sig-nature.mp4?expires=123&sig=A%2Bb%2Fc%3D"
		upstreamURL = "https://vod.llmroute.cc" + suffix
		publicURL   = "https://vod.moshu.cloud" + suffix
	)
	for _, tc := range []struct {
		path         string
		contentFirst bool
	}{
		{"/v1/videos", false},
		{"/v1/videos/generations", true},
	} {
		t.Run(strings.TrimPrefix(tc.path, "/"), func(t *testing.T) {
			var owner int64
			upstream := &grokMediaSlotUpstream{call: func(req *http.Request, id int64) (*http.Response, error) {
				require.Equal(t, "video.example", req.URL.Host)
				resp := &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"application/json"}}}
				if req.Method == http.MethodPost {
					owner = id
					require.Equal(t, "/v1/videos", req.URL.Path)
					resp.Body = io.NopCloser(strings.NewReader(`{"id":"task-1","status":"queued","video":{"url":"` + upstreamURL + `"}}`))
					return resp, nil
				}
				require.Equal(t, owner, id)
				switch req.URL.Path {
				case "/v1/videos/task-1":
					resp.Body = io.NopCloser(strings.NewReader(`{"id":"task-1","status":"completed","url":"` + upstreamURL + `"}`))
				case "/v1/videos/task-1/content":
					require.True(t, service.HTTPUpstreamRedirectsDisabled(req.Context()))
					resp.StatusCode = http.StatusFound
					resp.Header = http.Header{"Location": {upstreamURL}, "Content-Length": {"12"}}
					resp.Body = io.NopCloser(strings.NewReader("redirect doc"))
				default:
					t.Fatalf("unexpected upstream path %q", req.URL.Path)
				}
				return resp, nil
			}}
			h, slots, bindings, usage := newVideoPlatformTestHandler(t, upstream)
			router := gin.New()
			groupID, keyID := int64(24), int64(20)
			price := 0.25
			router.Use(func(c *gin.Context) {
				c.Set(string(middleware.ContextKeyAPIKey), &service.APIKey{
					ID: keyID, UserID: 10, User: &service.User{ID: 10}, GroupID: &groupID,
					Group: &service.Group{ID: groupID, Platform: service.PlatformVideo, AllowImageGeneration: true,
						RateMultiplier: 1, VideoPrice720P: &price},
				})
				c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 10, Concurrency: 5})
			})
			router.POST(tc.path, h.SeedanceVideos)
			router.GET(tc.path+"/:request_id", h.SeedanceVideos)
			router.GET(tc.path+"/:request_id/content", h.SeedanceVideos)
			do := func(method, path, body string) *httptest.ResponseRecorder {
				req := httptest.NewRequest(method, tc.path+path, strings.NewReader(body))
				req.Header.Set("Content-Type", "application/json")
				w := httptest.NewRecorder()
				router.ServeHTTP(w, req)
				slots.assertReleased(t)
				return w
			}
			created := do(http.MethodPost, "", `{"model":"seedance-2.0-720p","duration":6,"prompt":"waves"}`)
			require.Equal(t, http.StatusOK, created.Code, created.Body.String())
			require.Equal(t, publicURL, gjson.Get(created.Body.String(), "video.url").String())
			require.Positive(t, owner)
			require.Equal(t, owner, bindings.owner)
			require.Len(t, bindings.pending, 1)
			ownerWrites := bindings.writes
			keyID = 21
			require.Equal(t, http.StatusNotFound, do(http.MethodGet, "/task-1/content", "").Code)
			require.Equal(t, 1, upstream.calls)
			require.Empty(t, bindings.billed)
			require.Empty(t, usage.totals())
			keyID = 20
			status := func() {
				w := do(http.MethodGet, "/task-1", "")
				require.Equal(t, http.StatusOK, w.Code, w.Body.String())
				require.Equal(t, publicURL, gjson.Get(w.Body.String(), "url").String())
			}
			content := func() {
				w := do(http.MethodGet, "/task-1/content", "")
				require.Equal(t, http.StatusTemporaryRedirect, w.Code, w.Body.String())
				require.Equal(t, publicURL, w.Header().Get("Location"))
				require.Equal(t, "private, no-store", w.Header().Get("Cache-Control"))
				require.Equal(t, "no-referrer", w.Header().Get("Referrer-Policy"))
				require.Empty(t, w.Body.Bytes())
				require.Contains(t, []string{"", "0"}, w.Header().Get("Content-Length"))
			}
			// Either lookup may be the first proof of completion.
			if tc.contentFirst {
				content()
			} else {
				status()
			}
			require.Len(t, usage.totals(), 1)
			status()
			content()
			require.Equal(t, 4, upstream.calls)
			require.Equal(t, ownerWrites, bindings.writes)
			require.Len(t, bindings.billed, 1)
			require.Equal(t, []float64{6 * price}, usage.totals())
			log := usage.first()
			require.Equal(t, service.StableGrokVideoBillingRequestID(service.SeedanceTaskKey("task-1")), log.RequestID)
			require.Equal(t, owner, log.AccountID)
			require.Equal(t, "seedance-2.0-720p", log.Model)
			require.Equal(t, 1, log.VideoCount)
			require.NotNil(t, log.VideoDurationSeconds)
			require.Equal(t, 6, *log.VideoDurationSeconds)
		})
	}
}

// A synchronous in-memory usage repository lets the test check the final priced
// usage row as well as the shared claim without writing to an external database.
func newVideoPlatformTestHandler(t *testing.T, upstream service.HTTPUpstream) (*OpenAIGatewayHandler, *grokMediaSlotsCache, *grokMediaSlotBindings, *cachedBillingUsageRepo) {
	t.Helper()
	accounts := make([]service.Account, 2)
	for i := range accounts {
		accounts[i] = service.Account{
			ID: int64(i + 1), Platform: service.PlatformVideo, Type: service.AccountTypeAPIKey,
			GroupIDs: []int64{24}, Status: service.StatusActive, Schedulable: true, Concurrency: 5,
			Credentials: map[string]any{"api_key": "test", "base_url": "https://video.example",
				"video_provider": service.VideoProviderSeedance, "video_protocol": service.VideoProtocolOpenAI},
		}
	}
	repo := openAIImagesFailoverAccountRepo{accounts: accounts}
	slots := &grokMediaSlotsCache{accounts: map[string]int64{}, users: map[string]int64{}}
	concurrency := service.NewConcurrencyService(slots)
	bindings := &grokMediaSlotBindings{}
	usage := &cachedBillingUsageRepo{}
	cfg := &config.Config{RunMode: config.RunModeSimple}
	billing := service.NewBillingCacheService(nil, nil, nil, nil, nil, nil, cfg, nil)
	t.Cleanup(billing.Stop)
	gateway := service.NewOpenAIGatewayService(repo, usage, nil, nil, nil, nil, bindings, cfg, nil, concurrency,
		service.NewBillingService(cfg, nil), nil, billing, upstream, service.NewDeferredService(repo, nil, 0),
		nil, nil, nil, nil, nil, nil, nil)
	h := NewOpenAIGatewayHandler(gateway, concurrency, billing, service.NewAPIKeyService(nil, nil, nil, nil, nil, nil, cfg),
		nil, nil, nil, nil, nil, cfg)
	return h, slots, bindings, usage
}
