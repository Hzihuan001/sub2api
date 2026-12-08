package migrations

import (
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const compositeRouteTargetPlatformConstraint = "composite_model_routes_target_platform_check"

// TestCompositeRoutesKiroMigration 校验 229 号迁移把 227 漏掉的 kiro 加进
// composite_model_routes.target_platform 的 CHECK 约束。
//
// 227 用 DROP + 重建的写法把国产 3 家加入该约束时，重建的列表里没有本 fork
// 独有的 kiro，导致管理端保存 target_platform='kiro' 的 composite 路由违约失败。
func TestCompositeRoutesKiroMigration(t *testing.T) {
	content, err := FS.ReadFile("229_composite_routes_add_kiro.sql")
	require.NoError(t, err)

	sql := strings.Join(strings.Fields(string(content)), " ")
	require.Contains(t, sql, "DROP CONSTRAINT IF EXISTS "+compositeRouteTargetPlatformConstraint)
	require.Contains(t, sql,
		"CHECK (target_platform IN ('anthropic', 'openai', 'gemini', 'antigravity', 'kiro', 'grok', 'kimi', 'zhipu', 'deepseek', 'cursor'))")
}

// The final schema relies on the application platform catalog for composite_model_routes validation.
func TestCompositeRouteTargetPlatformFinalStateUsesPlatformCatalog(t *testing.T) {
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
		if strings.Contains(string(body), compositeRouteTargetPlatformConstraint) {
			touching = append(touching, name)
		}
	}
	require.NotEmpty(t, touching, "no migration touches %s", compositeRouteTargetPlatformConstraint)
	sort.Strings(touching) // 与 ApplyMigrations 的执行顺序一致
	last := touching[len(touching)-1]

	body, err := FS.ReadFile(last)
	require.NoError(t, err)
	normalized := strings.Join(strings.Fields(string(body)), " ")
	require.Contains(t, normalized, "ALTER TABLE composite_model_routes DROP CONSTRAINT IF EXISTS "+compositeRouteTargetPlatformConstraint)
	require.NotContains(t, normalized, "ADD CONSTRAINT "+compositeRouteTargetPlatformConstraint)
}
