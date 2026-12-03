package admin

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestGroupListUpstreamPricingVisibility(t *testing.T) {
	for _, tc := range []struct {
		name         string
		site         string
		role         string
		simple       bool
		showUpstream bool
	}{
		{name: "L1 admin", site: "l1", role: service.RoleAdmin, showUpstream: true},
		{name: "main admin", site: "main", role: service.RoleAdmin},
		{name: "L1 operator", site: "l1", role: service.RoleOperator},
		{name: "L1 simple mode", site: "l1", role: service.RoleAdmin, simple: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc := newStubAdminService()
			svc.groups = []service.Group{
				{
					ID: 1, Name: "DeepSeek", Status: service.StatusActive, Platform: service.PlatformDeepseek,
					SubscriptionType:  service.SubscriptionTypeStandard,
					UpstreamRateRange: &service.GroupUpstreamRateRange{Min: 0, Max: 0.3},
				},
				{
					ID: 2, Name: "Kimi", Status: service.StatusActive, Platform: service.PlatformKimi,
					SubscriptionType: service.SubscriptionTypeStandard,
				},
			}
			cfg := &config.Config{}
			cfg.Gateway.ImageRelay.Role = tc.site
			if tc.simple {
				cfg.RunMode = config.RunModeSimple
			}
			h := NewGroupHandlerWithConfig(svc, nil, nil, cfg)
			r := gin.New()
			r.GET("/groups", func(c *gin.Context) {
				c.Set(string(middleware.ContextKeyUserRole), tc.role)
				h.List(c)
			})

			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/groups", nil))
			require.Equal(t, http.StatusOK, rec.Code)
			var body struct {
				Data struct {
					ShowUpstreamPricing *bool            `json:"show_upstream_pricing"`
					Items               []map[string]any `json:"items"`
				} `json:"data"`
			}
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
			if !tc.showUpstream {
				require.Nil(t, body.Data.ShowUpstreamPricing)
				require.NotContains(t, rec.Body.String(), "upstream_rate_range")
				return
			}
			require.NotNil(t, body.Data.ShowUpstreamPricing)
			require.True(t, *body.Data.ShowUpstreamPricing)
			require.Len(t, body.Data.Items, 2)
			require.Equal(t, map[string]any{"min": 0.0, "max": 0.3}, body.Data.Items[0]["upstream_rate_range"])
			require.NotContains(t, body.Data.Items[1], "upstream_rate_range")
		})
	}
}
