package main

import "testing"

func TestVariantDuration(t *testing.T) {
	got, err := playlistDuration("#EXTM3U\n#EXTINF:4.0,\nv480p_file000.ts\n#EXTINF:2.13,\nv480p_file001.ts\n")
	if err != nil || got != 7 {
		t.Fatalf("duration=%d, error=%v", got, err)
	}
	if _, err := playlistDuration("#EXTM3U\n#EXTINF:NaN,\n"); err == nil {
		t.Fatal("accepted invalid duration")
	}
}

func TestFirstMediaFileAcceptsOnlyLocalObjects(t *testing.T) {
	playlist := "#EXTM3U\n../external.ts\nhttps://example.test/external.ts\nclip.ts?key=x\nclip.ts\n"
	if got := firstMediaFile(playlist, ".ts"); got != "clip.ts" {
		t.Fatalf("unexpected reference %q", got)
	}
}
