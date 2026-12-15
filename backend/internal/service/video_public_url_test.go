//go:build unit

package service

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestRewritePublicVideoURLPreservesSignedPathAndQuery(t *testing.T) {
	raw := "https://vod.llmroute.cc/v/v1.payload.signature.mp4?download=1&expires=123"
	require.Equal(t, "https://vod.moshu.cloud/v/v1.payload.signature.mp4?download=1&expires=123", rewritePublicVideoURL(raw))
	require.Equal(t, "https://vod.llmroute.cc.attacker.invalid/video.mp4", rewritePublicVideoURL("https://vod.llmroute.cc.attacker.invalid/video.mp4"))
	require.Equal(t, "https://other.example/video.mp4", rewritePublicVideoURL("https://other.example/video.mp4"))
}

func TestRewritePublicVideoURLsRewritesNestedFieldsWithoutChangingNumbers(t *testing.T) {
	body := []byte(`{"id":"task-1","url":"https://vod.llmroute.cc/v/a.mp4","video":{"video_url":"https://vod.llmroute.cc/v/b.mp4?x=1"},"counter":9007199254740993}`)
	rewritten := rewritePublicVideoURLs(body)
	require.Equal(t, "https://vod.moshu.cloud/v/a.mp4", gjson.GetBytes(rewritten, "url").String())
	require.Equal(t, "https://vod.moshu.cloud/v/b.mp4?x=1", gjson.GetBytes(rewritten, "video.video_url").String())
	require.Equal(t, "9007199254740993", gjson.GetBytes(rewritten, "counter").String())
}

func TestRewritePublicVideoURLLeavesNonURLFieldsAndSignedBytesIntact(t *testing.T) {
	const raw = `  { "prompt":"https://vod.llmroute.cc/v/prompt.mp4", "id":900719925474099312, "metadata":{"urls":["https://vod.llmroute.cc/v/a.mp4?q=%2B%2f&d=3&d=0", "https://vod.moshu.cloud/v/unchanged.mp4"]}, "data":[{"download_url":"https://vod.llmroute.cc/v/b.mp4?sig=A%2B%3D&z=+"}], "progress":1.00 } `
	want := strings.Replace(strings.Replace(raw, "llmroute.cc/v/a", "moshu.cloud/v/a", 1), "llmroute.cc/v/b", "moshu.cloud/v/b", 1)
	got := rewritePublicVideoURLs([]byte(raw))
	require.Equal(t, want, string(got))
	require.Equal(t, got, rewritePublicVideoURLs(got))
	escaped := rewritePublicVideoURLs([]byte(`{"video":{"url":"https:\/\/vod.llmroute.cc\/v\/test.mp4?x=a&b=%2B"}}`))
	require.Equal(t, "https://vod.moshu.cloud/v/test.mp4?x=a&b=%2B", gjson.GetBytes(escaped, "video.url").String())
	for _, invalid := range []string{"https://vod.llmroute.cc", "https://vod.llmroute.cc?x=1", "http://vod.llmroute.cc/a", "https://vod.llmroute.cc@a.example/a", "https://vod.llmroute.cc:444/a", "https://other.example/?to=https://vod.llmroute.cc/v/a.mp4"} {
		require.Equal(t, invalid, rewritePublicVideoURL(invalid))
	}
}
