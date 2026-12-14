package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestVideoProviderRegistryKeepsFutureProvidersDisabled(t *testing.T) {
	seedance, ok := LookupVideoProvider(VideoProviderSeedance)
	require.True(t, ok)
	require.True(t, seedance.Implemented)
	require.Contains(t, seedance.Protocols, VideoProtocolArk)
	require.Contains(t, seedance.Protocols, VideoProtocolOpenAI)
	require.NotContains(t, seedance.Protocols, VideoProtocolNative)

	wan, ok := LookupVideoProvider(VideoProviderWan)
	require.True(t, ok)
	require.False(t, wan.Implemented)
	unknown, ok := LookupVideoProvider("unknown")
	require.False(t, ok)
	require.Empty(t, unknown.ID)
}

func TestVideoAccountCapabilityUsesProviderBoundary(t *testing.T) {
	account := &Account{
		Platform: PlatformVideo,
		Type:     AccountTypeAPIKey,
		Credentials: map[string]any{
			"base_url": "https://video.example",
			"api_key":  "secret",
		},
	}
	require.Equal(t, VideoProviderSeedance, account.VideoProvider(), "legacy video rows default to Seedance")
	require.Equal(t, VideoProtocolOpenAI, account.VideoProtocol(), "legacy video rows default to OpenAI video protocol")
	require.True(t, account.SupportsOpenAIEndpointCapability(OpenAIEndpointCapabilitySeedance))

	account.Credentials["video_provider"] = VideoProviderWan
	require.False(t, account.SupportsOpenAIEndpointCapability(OpenAIEndpointCapabilitySeedance))
	account.Credentials["video_provider"] = VideoProviderSeedance
	delete(account.Credentials, "api_key")
	require.False(t, account.SupportsOpenAIEndpointCapability(OpenAIEndpointCapabilitySeedance))
}

func TestVideoAccountProtocolMustMatchSeedanceEndpoint(t *testing.T) {
	account := &Account{Platform: PlatformVideo, Type: AccountTypeAPIKey, Credentials: map[string]any{
		"base_url":       "https://video.example",
		"api_key":        "secret",
		"video_provider": VideoProviderSeedance,
	}}
	require.NoError(t, account.ValidateVideoProtocolForEndpoint(SeedanceVideoEndpointCreate))
	require.Error(t, account.ValidateVideoProtocolForEndpoint(SeedanceEndpointCreate))

	account.Credentials["video_protocol"] = VideoProtocolArk
	require.NoError(t, account.ValidateVideoProtocolForEndpoint(SeedanceEndpointCreate))
	require.Error(t, account.ValidateVideoProtocolForEndpoint(SeedanceVideoEndpointCreate))

	account.Credentials["video_protocol"] = VideoProtocolNative
	require.ErrorContains(t, account.ValidateVideoProtocolForEndpoint(SeedanceVideoEndpointCreate), "no registered adapter")
	require.False(t, account.SupportsOpenAIEndpointCapability(OpenAIEndpointCapabilitySeedance))
}
