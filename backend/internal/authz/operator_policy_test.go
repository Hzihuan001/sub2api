//go:build unit

package authz

import (
	"net/http"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/stretchr/testify/require"
)

func TestOperatorPolicyExplicitAllowAndDefaultDeny(t *testing.T) {
	allowed := []struct{ method, path string }{
		{http.MethodGet, "/api/v1/admin/dashboard/stats"},
		{http.MethodGet, "/api/v1/admin/ops/ws/qps"},
		{http.MethodPut, "/api/v1/admin/ops/errors/:id/resolve"},
		{http.MethodPost, "/api/v1/admin/users/batch-limits"},
		{http.MethodPost, "/api/v1/admin/users/:id/api-keys"},
		{http.MethodPut, "/api/v1/admin/api-keys/:id"},
		{http.MethodDelete, "/api/v1/admin/api-keys/:id"},
		{http.MethodGet, "/api/v1/admin/groups/all"},
		{http.MethodPost, "/api/v1/admin/announcements"},
		{http.MethodDelete, "/api/v1/admin/redeem-codes/:id"},
		{http.MethodPut, "/api/v1/admin/promo-codes/:id"},
		{http.MethodGet, "/api/v1/admin/usage/cleanup-tasks"},
		{http.MethodGet, "/api/v1/admin/usage/filter-options"},
		{http.MethodPost, "/api/v1/admin/compliance/accept"},
	}
	for _, route := range allowed {
		require.True(t, CanAccessRoute(domain.RoleOperator, route.method, route.path), "%s %s", route.method, route.path)
	}

	denied := []struct{ method, path string }{
		{http.MethodPost, "/api/v1/admin/dashboard/aggregation/backfill"},
		{http.MethodPut, "/api/v1/admin/ops/alert-rules/:id"},
		{http.MethodPut, "/api/v1/admin/ops/runtime/logging"},
		{http.MethodGet, "/api/v1/admin/ops/advanced-settings"},
		{http.MethodPost, "/api/v1/admin/ops/system-logs/cleanup"},
		{http.MethodPost, "/api/v1/admin/usage/cleanup-tasks"},
		{http.MethodPost, "/api/v1/admin/usage/cleanup-tasks/:id/cancel"},
		{http.MethodGet, "/api/v1/admin/settings"},
		{http.MethodGet, "/api/v1/admin/accounts"},
		{http.MethodGet, "/api/v1/admin/plugins"},
		{http.MethodPost, "/api/v1/admin/plugins/:id/enable"},
		{http.MethodGet, "/api/v1/admin/audit-logs"},
		{http.MethodGet, "/api/v1/admin/future-upstream-route"},
	}
	for _, route := range denied {
		require.False(t, CanAccessRoute(domain.RoleOperator, route.method, route.path), "%s %s", route.method, route.path)
	}
}

func TestAdminBypassesRouteTableAndUserCannotUseIt(t *testing.T) {
	unknown := "/api/v1/admin/future-upstream-route"
	require.True(t, CanAccessRoute(domain.RoleAdmin, http.MethodPatch, unknown))
	require.False(t, CanAccessRoute(domain.RoleUser, http.MethodGet, "/api/v1/admin/dashboard/stats"))
}

func TestCanAccessRouteWithPolicyHonorsConfiguredPermission(t *testing.T) {
	policy := DefaultOperatorPolicy()
	policy.Permissions[string(PermissionDashboardRead)] = false

	require.False(t, CanAccessRouteWithPolicy(domain.RoleOperator, http.MethodGet, "/api/v1/admin/dashboard/stats", policy))
	require.True(t, CanAccessRouteWithPolicy(domain.RoleOperator, http.MethodGet, "/api/v1/admin/usage", policy))
	require.True(t, CanAccessRouteWithPolicy(domain.RoleAdmin, http.MethodGet, "/api/v1/admin/dashboard/stats", policy))
}

func TestDefaultOperatorPolicyKeepsFinancialDataOptIn(t *testing.T) {
	policy := DefaultOperatorPolicy()
	require.False(t, policy.Allows(PermissionFinanceUserBalanceRead))
	require.False(t, policy.Allows(PermissionFinanceUserChargeRead))
	require.False(t, policy.Allows(PermissionFinanceStandardCostRead))
	require.False(t, policy.Allows(PermissionFinanceUpstreamCostRead))
	require.False(t, policy.Allows(PermissionFinanceProfitRead))
	require.True(t, policy.Allows(PermissionUsersRead))
}

func TestOperatorWritePermissionAlsoRequiresItsReadPermission(t *testing.T) {
	policy := DefaultOperatorPolicy()
	policy.Permissions[string(PermissionUsersRead)] = false
	require.False(t, policy.Allows(PermissionUsersWrite))
	require.False(t, CanAccessRouteWithPolicy(domain.RoleOperator, http.MethodPost, "/api/v1/admin/users", policy))
}

func TestExpandedModuleAndSettingsPermissionsAreDefaultDenyAndConfigurable(t *testing.T) {
	for _, route := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/v1/admin/accounts"},
		{http.MethodGet, "/api/v1/admin/groups"},
		{http.MethodGet, "/api/v1/admin/settings"},
		{http.MethodGet, "/api/v1/admin/settings/email-templates"},
	} {
		require.False(t, CanAccessRoute(domain.RoleOperator, route.method, route.path), "%s %s", route.method, route.path)
	}

	policy := DefaultOperatorPolicy()
	policy.Permissions[string(PermissionAccountsRead)] = true
	policy.Permissions[string(PermissionSettingsEmailRead)] = true
	policy.Permissions[string(PermissionSettingsEmailWrite)] = true
	require.True(t, CanAccessRouteWithPolicy(domain.RoleOperator, http.MethodGet, "/api/v1/admin/accounts", policy))
	require.True(t, CanAccessRouteWithPolicy(domain.RoleOperator, http.MethodGet, "/api/v1/admin/settings/email-templates", policy))
	require.True(t, CanAccessRouteWithPolicy(domain.RoleOperator, http.MethodPost, "/api/v1/admin/settings/email-template-preview", policy))
}

func TestSettingsBackupPermissionDoesNotGrantBackupAPIAccess(t *testing.T) {
	policy := FailClosedOperatorPolicy()
	policy.Permissions[string(PermissionSettingsBackupRead)] = true
	policy.Permissions[string(PermissionSettingsBackupWrite)] = true
	require.False(t, CanAccessRouteWithPolicy(domain.RoleOperator, http.MethodGet, "/api/v1/admin/backups/:id/download-url", policy))
	require.False(t, CanAccessRouteWithPolicy(domain.RoleOperator, http.MethodPost, "/api/v1/admin/backups/:id/restore", policy))
	policy.Permissions[string(PermissionBackupsRead)] = true
	require.True(t, CanAccessRouteWithPolicy(domain.RoleOperator, http.MethodGet, "/api/v1/admin/backups", policy))
	require.True(t, CanAccessRouteWithPolicy(domain.RoleOperator, http.MethodGet, "/api/v1/admin/backups/s3-config", policy))
	require.False(t, CanAccessRouteWithPolicy(domain.RoleOperator, http.MethodPost, "/api/v1/admin/backups", policy))
	policy.Permissions[string(PermissionBackupsWrite)] = true
	require.True(t, CanAccessRouteWithPolicy(domain.RoleOperator, http.MethodDelete, "/api/v1/admin/backups/:id", policy))
}

func TestSettingsEntryIsAvailableWithScopedReadPermission(t *testing.T) {
	policy := FailClosedOperatorPolicy()
	policy.Permissions[string(PermissionSettingsGatewayRead)] = true
	require.True(t, CanAccessRouteWithPolicy(domain.RoleOperator, http.MethodGet, "/api/v1/admin/settings", policy))
	require.False(t, CanAccessRouteWithPolicy(domain.RoleOperator, http.MethodPut, "/api/v1/admin/settings", policy))
}

func TestAdminAPIKeyRoutesRemainAdminOnly(t *testing.T) {
	policy := DefaultOperatorPolicy()
	policy.Permissions[string(PermissionSettingsSecurityRead)] = true
	policy.Permissions[string(PermissionSettingsSecurityWrite)] = true

	for _, route := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/v1/admin/settings/admin-api-key"},
		{http.MethodPost, "/api/v1/admin/settings/admin-api-key/regenerate"},
		{http.MethodDelete, "/api/v1/admin/settings/admin-api-key"},
		{http.MethodPost, "/api/v1/admin/settings/admin-api-keys"},
		{http.MethodPut, "/api/v1/admin/settings/admin-api-keys/:id"},
		{http.MethodDelete, "/api/v1/admin/settings/admin-api-keys/:id"},
	} {
		require.False(t, CanAccessRouteWithPolicy(domain.RoleOperator, route.method, route.path, policy), "%s %s", route.method, route.path)
	}
}
