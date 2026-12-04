package entity

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

// hlsLinkSigner rewrites the stored hls_url of a VOD into the expiring signed
// path clients must use (pkg/hlslink). Nil = links are returned as stored
// (dev stack and benchmarks, where MinIO is read directly).
var hlsLinkSigner func(string) string

// SetHLSLinkSigner installs the signer once at startup (HLS_LINK_SECRET).
func SetHLSLinkSigner(f func(string) string) { hlsLinkSigner = f }

// SignHLSLink applies the installed signer, if any.
func SignHLSLink(path string) string {
	if hlsLinkSigner == nil {
		return path
	}
	return hlsLinkSigner(path)
}

var hlsMediaBase string

func SetHLSMediaBase(base string) { hlsMediaBase = strings.TrimRight(base, "/") }

func AutoThumbnailPath(videoID string) string {
	return "/hls-streams/videos/" + videoID + "/thumbnail.jpg"
}

func FormatVideoDuration(seconds int) string {
	return fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
}

// PlaybackThumbnail signs only the generated image belonging to this video.
// Custom thumbnail URLs already follow the public image upload flow.
func (v Video) PlaybackThumbnail() string {
	if v.ThumbnailUrl != AutoThumbnailPath(v.ID) {
		return v.ThumbnailUrl
	}
	return hlsMediaBase + SignHLSLink(v.ThumbnailUrl)
}

// SetThumbnail keeps the canonical path when Studio sends the current signed
// thumbnail back as part of an otherwise unrelated edit.
func (v *Video) SetThumbnail(value string) {
	if v.ThumbnailUrl == AutoThumbnailPath(v.ID) {
		if u, err := url.Parse(value); err == nil && strings.HasPrefix(u.Path, "/s/") &&
			strings.HasSuffix(u.Path, "/"+v.ID+"/thumbnail.jpg") {
			return
		}
	}
	v.ThumbnailUrl = value
}

// MarshalJSON signs hls_url on the way out, so every endpoint that returns a
// Video only ever hands out signed media links. Handlers already decide who
// may receive a Video (ViewableBy), which makes the signed link the media's
// access check too: the stored /hls-streams/... path is refused by nginx.
func (v Video) MarshalJSON() ([]byte, error) {
	type plain Video
	p := plain(v)
	p.HLSUrl = SignHLSLink(p.HLSUrl)
	p.ThumbnailUrl = v.PlaybackThumbnail()
	return json.Marshal(p)
}
