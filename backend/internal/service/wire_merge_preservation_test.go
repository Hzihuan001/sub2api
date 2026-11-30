//go:build unit

package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestProvideAccountUsageServicePreservesKiroAndAgentIdentityDependencies(t *testing.T) {
	kiro := &KiroTokenProvider{}
	gateway := &OpenAIGatewayService{}
	ops := &OpsService{}

	svc := ProvideAccountUsageService(
		nil, nil, nil, nil, nil, nil, nil, nil,
		NewUsageCache(), nil, nil, gateway, kiro, ops,
	)

	require.Equal(t, kiro, svc.kiroTokenProvider)
	require.Equal(t, gateway, svc.agentIdentityWS)
	require.Same(t, ops, svc.opsMonitoring)
}

func TestProvideAccountTestServicePreservesKiroAndAgentIdentityDependencies(t *testing.T) {
	kiro := &KiroTokenProvider{}
	gateway := &OpenAIGatewayService{}
	pluginManager := &PluginManager{}

	svc := ProvideAccountTestService(
		nil, nil, nil, kiro, nil, nil, nil, nil, nil, gateway, nil, pluginManager,
	)

	require.Equal(t, kiro, svc.kiroTokenProvider)
	require.Equal(t, gateway, svc.agentIdentityWS)
	require.Equal(t, pluginManager, svc.pluginManager)
}
