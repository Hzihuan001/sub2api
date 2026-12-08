package migrations

import (
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const userPlatformQuotaPlatformConstraint = "user_platform_quotas_platform_check"

// TestUserPlatformQuotasRestoreKiroMigration 校验 227 号迁移把 224 漏掉的 kiro
// 重新加回 user_platform_quotas.platform 的 CHECK 约束。
//
// kiro 自 145 号迁移起就在约束内，224 号用 DROP + 重建的写法加国产 3 家时漏掉了它，
// 等于回退了 145。约束缺 kiro 时，注册预填充 9 平台默认配额会因该行违约中止整条
// INSERT → 快照 fail-open 仅 warn → 新用户零配额行（缺失配额行 = 无限额）。
func TestUserPlatformQuotasRestoreKiroMigration(t *testing.T) {
	content, err := FS.ReadFile("227_user_platform_quotas_restore_kiro.sql")
	require.NoError(t, err)

	sql := strings.Join(strings.Fields(string(content)), " ")
	require.Contains(t, sql, "DROP CONSTRAINT IF EXISTS user_platform_quotas_platform_check")
	require.Contains(t, sql,
		"CHECK (platform IN ('anthropic', 'openai', 'gemini', 'antigravity', 'kiro', 'grok', 'kimi', 'zhipu', 'deepseek', 'cursor'))")
}

// The final schema relies on the application platform catalog for user_platform_quotas validation.
func TestUserPlatformQuotaPlatformCheckFinalStateUsesPlatformCatalog(t *testing.T) {
	entries, err := FS.ReadDir(".")
	require.NoError(t, err)

	var touching []string
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".sql") {
			continue
		}
		body, readErr := FS.ReadFile(name)
		require.NoError(t, readErr)
		if strings.Contains(string(body), userPlatformQuotaPlatformConstraint) {
			touching = append(touching, name)
		}
	}
	require.NotEmpty(t, touching, "no migration touches user_platform_quotas_platform_check")
	sort.Strings(touching) // 与 ApplyMigrations 的执行顺序一致
	last := touching[len(touching)-1]

	body, err := FS.ReadFile(last)
	require.NoError(t, err)
	normalized := strings.Join(strings.Fields(string(body)), " ")
	require.Contains(t, normalized, "ALTER TABLE user_platform_quotas DROP CONSTRAINT IF EXISTS "+userPlatformQuotaPlatformConstraint)
	require.NotContains(t, normalized, "ADD CONSTRAINT "+userPlatformQuotaPlatformConstraint)
}
