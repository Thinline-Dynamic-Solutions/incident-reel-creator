package reel

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// span is a stretch of a clip, in seconds.
type span struct{ from, to float64 }

// locate finds where each name was said in the clip, using Whisper's word times.
// It fails if any name can't be found, since an unmuted name must never air.
func locate(names []string, heard []Word) ([]span, error) {
	var out []span
	for _, name := range names {
		want := words(name)
		if len(want) == 0 {
			continue
		}
		found := false
		for i := 0; i+len(want) <= len(heard); i++ {
			hits := 0
			for j, w := range want {
				if alike(w, norm(heard[i+j].Text)) {
					hits++
				}
			}
			if hits*2 >= len(want) {
				out = append(out, span{heard[i].Start - 0.15, heard[i+len(want)-1].End + 0.15})
				found = true
			}
		}
		if !found {
			return nil, fmt.Errorf("couldn't find %q in the audio", name)
		}
	}
	return out, nil
}

// said reports whether any part of the names can still be heard.
func said(names []string, heard []Word) bool {
	for _, name := range names {
		for _, w := range words(name) {
			if len(w) < 3 {
				continue
			}
			for _, h := range heard {
				if alike(w, norm(h.Text)) {
					return true
				}
			}
		}
	}
	return false
}

// alike allows for the two transcripts spelling a name differently ("Lucek", "Lusik").
func alike(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	if a == b {
		return true
	}
	if len(a) >= 4 && len(b) >= 4 && a[:3] == b[:3] {
		return true
	}
	return len(a) >= 5 && edits(a, b) <= (len(a)+1)/3
}

// words splits a name into normalized words.
func words(name string) []string {
	var out []string
	for _, f := range strings.Fields(name) {
		if w := norm(f); w != "" {
			out = append(out, w)
		}
	}
	return out
}

func edits(a, b string) int {
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(b)]
}

// mute silences the spans of a WAV file in place.
func mute(ctx context.Context, path string, spans []span) error {
	var on []string
	for _, s := range spans {
		on = append(on, fmt.Sprintf("between(t,%.3f,%.3f)", max(0, s.from), s.to))
	}
	tmp := path + ".muted.wav"
	cmd := exec.CommandContext(ctx, "ffmpeg", "-v", "error", "-y", "-i", path,
		"-af", fmt.Sprintf("volume=enable='%s':volume=0", strings.Join(on, "+")), tmp)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("mute: %v: %s", err, tail(string(out), 300))
	}
	return os.Rename(tmp, path)
}
