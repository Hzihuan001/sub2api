package service

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
)

const (
	upstreamVideoPublicOrigin = "https://vod.llmroute.cc"
	publicVideoOrigin         = "https://vod.moshu.cloud"
)

// Never parse and rebuild a signed path or its query string.
func rewritePublicVideoURL(raw string) string {
	if suffix, ok := strings.CutPrefix(raw, upstreamVideoPublicOrigin+"/"); ok {
		return publicVideoOrigin + "/" + suffix
	}
	return raw
}

func isVideoEdgeURL(raw string) bool {
	return strings.HasPrefix(raw, upstreamVideoPublicOrigin+"/") || strings.HasPrefix(raw, publicVideoOrigin+"/")
}

// Only known output fields can prove delivery. Never charge for references,
// thumbnails, prompts or an arbitrary URL elsewhere in the JSON.
func videoResultURL(body []byte, edgeOnly bool) string {
	for _, path := range []string{
		"url", "video_url", "download_url", "video.url", "video.video_url", "video.download_url",
		"content.video_url", "content.url", "data.url", "data.video_url", "data.download_url",
		"data.video.url", "data.0.url", "data.0.video_url", "output.video_url", "output.url", "result.video_url", "result.url",
	} {
		value := gjson.GetBytes(body, path)
		if value.Type != gjson.String {
			continue
		}
		raw := strings.TrimSpace(value.Str)
		if isVideoEdgeURL(raw) || (!edgeOnly && (strings.HasPrefix(raw, "https://") || strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "/"))) {
			return raw
		}
	}
	return ""
}

// Visit URL fields in task objects and arrays. Splice only the changed
// strings so IDs, number precision, prompts and arbitrary metadata survive.
func rewritePublicVideoURLs(body []byte) []byte {
	if !json.Valid(body) {
		return body
	}
	var out []byte
	last := 0
	var visit func(gjson.Result, bool)
	visit = func(node gjson.Result, urlField bool) {
		if node.Type == gjson.JSON {
			object := node.IsObject()
			node.ForEach(func(key, value gjson.Result) bool {
				field := urlField
				if object {
					name := strings.ToLower(key.Str)
					field = name == "url" || name == "urls" || name == "video" ||
						strings.HasSuffix(name, "_url") || strings.HasSuffix(name, "_urls") ||
						name == "videourl" || name == "downloadurl"
				}
				visit(value, field)
				return true
			})
			return
		}
		if !urlField || node.Type != gjson.String || !strings.HasPrefix(node.Str, upstreamVideoPublicOrigin+"/") {
			return
		}
		out = append(out, body[last:node.Index]...)
		if strings.HasPrefix(node.Raw, "\""+upstreamVideoPublicOrigin+"/") {
			out = append(out, "\""+publicVideoOrigin...)
			last = node.Index + 1 + len(upstreamVideoPublicOrigin)
			return
		}
		// JSON may escape the slashes or even characters of the origin.
		encoded, _ := json.Marshal(rewritePublicVideoURL(node.Str))
		out = append(out, encoded...)
		last = node.Index + len(node.Raw)
	}
	visit(gjson.ParseBytes(body), false)
	if last == 0 {
		return body
	}
	return append(out, body[last:]...)
}

func isVideoRedirect(status int) bool {
	switch status {
	case http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther, http.StatusTemporaryRedirect, http.StatusPermanentRedirect:
		return true
	}
	return false
}

func videoRedirectLocation(resp *http.Response) (string, error) {
	if !isVideoRedirect(resp.StatusCode) {
		return "", fmt.Errorf("video content expected a redirect, got HTTP %d", resp.StatusCode)
	}
	raw := strings.TrimSpace(resp.Header.Get("Location"))
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.Hostname() == "" || parsed.User != nil || strings.ContainsAny(raw, "\r\n\\") {
		return "", fmt.Errorf("video content redirect missing or invalid location")
	}
	return rewritePublicVideoURL(raw), nil
}

// Do not use Gin Redirect or copy upstream entity headers. An upstream may
// include an HTML link (and its length) even when the client needs only a URL.
func writeVideoRedirect(c *gin.Context, status int, location string) {
	if isVideoEdgeURL(location) {
		status = http.StatusTemporaryRedirect
	}
	c.Header("Location", location)
	c.Header("Cache-Control", "private, no-store")
	c.Header("Referrer-Policy", "no-referrer")
	c.Header("Content-Length", "0")
	c.Status(status)
	c.Writer.WriteHeaderNow()
	MarkResponseCommitted(c)
}

func videoTaskResponseIsJSON(resp *http.Response) bool {
	kind, _, _ := strings.Cut(resp.Header.Get("Content-Type"), ";")
	kind = strings.ToLower(strings.TrimSpace(kind))
	return kind == "application/json" || strings.HasSuffix(kind, "+json")
}

// Video task metadata is small. Reject unexpected response types before
// touching the body, and bound even a mislabelled application/json response.
func readVideoTaskJSON(resp *http.Response, cfg *config.Config) ([]byte, error) {
	if resp.StatusCode == http.StatusNoContent {
		return nil, nil
	}
	if !videoTaskResponseIsJSON(resp) || (resp.StatusCode >= 300 && resp.StatusCode < 400) {
		return nil, fmt.Errorf("video task expected JSON, got HTTP %d", resp.StatusCode)
	}
	limit := min(resolveUpstreamResponseReadLimit(cfg), 2<<20)
	if resp.ContentLength > limit {
		return nil, ErrUpstreamResponseBodyTooLarge
	}
	body, err := readUpstreamResponseBodyLimited(resp.Body, limit)
	if err != nil {
		return nil, err
	}
	if !json.Valid(body) {
		return nil, fmt.Errorf("invalid JSON from video task endpoint")
	}
	return body, nil
}
