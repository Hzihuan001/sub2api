package service

import (
	"fmt"
	"strings"
)

// VideoProviderDefinition is the provider boundary for the independent video
// platform. Transport, task ownership, and billing stay shared in the gateway,
// while each provider can later register its own protocol and response mapper.
type VideoProviderDefinition struct {
	ID          string
	Protocols   []string
	Implemented bool
}

var videoProviderDefinitions = map[string]VideoProviderDefinition{
	VideoProviderSeedance: {
		ID: VideoProviderSeedance,
		// Seedance currently has two supported public task protocols. The
		// provider-native slot remains reserved until its adapter is added.
		Protocols:   []string{VideoProtocolOpenAI, VideoProtocolArk},
		Implemented: true,
	},
	// Reserved entries keep the account schema forward-compatible. They are
	// intentionally not schedulable until their provider adapters are added.
	VideoProviderWan: {
		ID:          VideoProviderWan,
		Protocols:   []string{VideoProtocolOpenAI, VideoProtocolNative},
		Implemented: false,
	},
	VideoProviderMiniMax: {
		ID:          VideoProviderMiniMax,
		Protocols:   []string{VideoProtocolOpenAI, VideoProtocolNative},
		Implemented: false,
	},
}

// DefaultVideoModelIDs returns conservative public aliases for a video group
// that has no account-specific model mapping yet. Once an upstream /v1/models
// catalog is synced, the account mappings are the source of truth and these
// aliases are no longer used for listing.
func DefaultVideoModelIDs() []string {
	return []string{"seedance-video", "seedance-2.0-720p", "seedance-2.5-720p"}
}

// LookupVideoProvider returns a copy of the registered provider definition.
func LookupVideoProvider(provider string) (VideoProviderDefinition, bool) {
	provider = strings.ToLower(strings.TrimSpace(provider))
	definition, ok := videoProviderDefinitions[provider]
	if !ok {
		return VideoProviderDefinition{}, false
	}
	definition.Protocols = append([]string(nil), definition.Protocols...)
	return definition, true
}

// VideoProvider returns the normalized provider configured on a video account.
// Missing provider values default to Seedance for accounts created before the
// provider selector existed.
func (a *Account) VideoProvider() string {
	if a == nil || a.Platform != PlatformVideo {
		return ""
	}
	provider := strings.ToLower(strings.TrimSpace(a.GetCredential("video_provider")))
	if provider == "" {
		return VideoProviderSeedance
	}
	return provider
}

// VideoProtocol returns the normalized protocol configured on a video
// account. Existing video rows created before this field existed retain the
// OpenAI-compatible task behavior.
func (a *Account) VideoProtocol() string {
	if a == nil || a.Platform != PlatformVideo {
		return ""
	}
	protocol := strings.ToLower(strings.TrimSpace(a.GetCredential("video_protocol")))
	if protocol == "" {
		return VideoProtocolOpenAI
	}
	return protocol
}

// SupportsVideoProvider reports whether this account can be selected by a
// currently implemented video adapter.
func (a *Account) SupportsVideoProvider() bool {
	if a == nil || a.Platform != PlatformVideo || a.Type != AccountTypeAPIKey {
		return false
	}
	definition, ok := LookupVideoProvider(a.VideoProvider())
	return ok && definition.Implemented && containsVideoProtocol(definition.Protocols, a.VideoProtocol()) &&
		strings.TrimSpace(a.GetCredential("base_url")) != "" && strings.TrimSpace(a.GetCredential("api_key")) != ""
}

// ValidateVideoProtocolForEndpoint prevents a video account configured for
// one Seedance protocol from being silently sent to another endpoint. The
// Ark task routes use SeedanceEndpoint*, while the OpenAI-compatible routes
// use SeedanceVideoEndpoint*. Provider-native protocols fail closed until a
// provider adapter implements them.
func (a *Account) ValidateVideoProtocolForEndpoint(endpoint GrokMediaEndpoint) error {
	if a == nil || a.Platform != PlatformVideo {
		return nil
	}
	if !endpoint.IsSeedance() {
		return fmt.Errorf("video account does not support endpoint %s", endpoint)
	}
	protocol := a.VideoProtocol()
	switch protocol {
	case VideoProtocolOpenAI:
		if endpoint.IsSeedanceVideo() {
			return nil
		}
	case VideoProtocolArk:
		if !endpoint.IsSeedanceVideo() {
			return nil
		}
	case VideoProtocolNative:
		return fmt.Errorf("video protocol %q has no registered adapter", protocol)
	}
	return fmt.Errorf("video protocol %q cannot handle endpoint %s", protocol, endpoint)
}
