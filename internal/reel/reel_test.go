package reel

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"math"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"testing"
)

func TestAlign(t *testing.T) {
	heard := []Word{
		{"76", 0.9, 1.2}, {"will", 1.2, 1.4}, {"be", 1.4, 1.6}, {"involved", 1.6, 1.8}, {"also", 1.8, 2.2},
		{"when", 2.2, 2.4}, {"he's", 2.4, 2.6}, {"released", 2.6, 3.0}, {"Behind", 3.5, 4.1}, {"Vannex", 4.1, 4.7},
	}
	got := align("76 will be en route also when he's relieved. Behind Vannex.", heard, 6)
	if len(got) != 11 {
		t.Fatalf("got %d words", len(got))
	}
	if got[0].Start != 0.9 || got[9].Text != "Behind" || got[9].Start != 3.5 || got[10].Start != 4.1 {
		t.Errorf("matched words lost their times: %+v", got)
	}
	// "en route" replaces "involved": spread between "be" (ends 1.6) and "also" (starts 1.8).
	if got[3].Start != 1.6 || got[4].End != 1.8 || got[3].End != got[4].Start {
		t.Errorf("unmatched words: %+v %+v", got[3], got[4])
	}
	for i := 1; i < len(got); i++ {
		if got[i].Start < got[i-1].Start {
			t.Errorf("times go backwards at %d: %+v", i, got)
		}
	}

	even := align("No whisper words here", nil, 4)
	if even[0].Start != 0 || even[3].End != 4 {
		t.Errorf("even spread: %+v", even)
	}
}

func TestFit(t *testing.T) {
	names := func(cs []Clip) string {
		var n []string
		for _, c := range cs {
			n = append(n, c.Src)
		}
		return strings.Join(n, "")
	}
	// abd runs 65s of radio + 2 gaps + lead and tail = 74.65s; abcd is 99.95s.
	clips := []Clip{{Src: "a", Duration: 20}, {Src: "b", Duration: 30}, {Src: "c", Duration: 25}, {Src: "d", Duration: 15}}
	if got := names(fit(clips, 80)); got != "acd" {
		t.Errorf("same priority kept %s, want the longest middle clip dropped (acd)", got)
	}
	// The result at the end outranks earlier color, and the first clip always stays.
	ranked := []Clip{{Src: "a", Duration: 20, Priority: 3}, {Src: "b", Duration: 10, Priority: 2},
		{Src: "c", Duration: 25, Priority: 3}, {Src: "d", Duration: 30, Priority: 1}}
	if got := names(fit(ranked, 80)); got != "abd" {
		t.Errorf("ranked kept %s, want abd", got)
	}
	if names(clips) != "abcd" {
		t.Error("fit changed its input")
	}
	if fit([]Clip{{Duration: 50}, {Duration: 50}}, 60) != nil {
		t.Error("two clips over the limit should not fit")
	}
	quiet := []Clip{{At: 0, Duration: 10}, {At: 600, Duration: 10}}
	if got, want := length(quiet), 0.45+10+0.3+1.0+10+8.6; math.Abs(got-want) > 1e-9 {
		t.Errorf("length with a minutes-later card = %v, want %v", got, want)
	}
}

func TestLocateNames(t *testing.T) {
	heard := []Word{{"It's", 0, 0.2}, {"a", 0.2, 0.3}, {"Matthew", 0.3, 0.7}, {"Lusik,", 0.7, 1.1}, {"he's", 1.2, 1.4}, {"taking", 1.4, 1.8}}
	spans, err := locate([]string{"MATTHEW LUCEK"}, heard)
	if err != nil || len(spans) != 1 || spans[0].from > 0.3 || spans[0].to < 1.1 {
		t.Fatalf("locate: %v %+v", err, spans)
	}
	if _, err := locate([]string{"FRANCESCA"}, heard); err == nil {
		t.Error("a name that isn't in the audio must fail")
	}
	if !said([]string{"MATTHEW LUCEK"}, heard) {
		t.Error("said should hear the name")
	}
	if said([]string{"MATTHEW LUCEK"}, heard[4:]) {
		t.Error("said heard a name that isn't there")
	}
}

func TestScriptCheck(t *testing.T) {
	s := script{Clips: []scriptClip{{Line: 0, Text: "Dispatch"}, {Line: 0, Text: "dup"}, {Line: 9, Text: "out of range"}, {Line: 2, Text: " "}}}
	if err := s.check(3, 0); err == nil {
		t.Error("one usable clip should skip")
	} else if _, ok := err.(skipError); !ok {
		t.Errorf("want skipError, got %T", err)
	}
	s = script{Clips: []scriptClip{{Line: 2, Text: "later"}, {Line: 0, Text: "first"}}}
	if err := s.check(3, 0); err != nil || len(s.Clips) != 2 {
		t.Errorf("check: %v %+v", err, s.Clips)
	}
	if err := (&script{Skip: true}).check(3, 0); err == nil || !strings.Contains(err.Error(), "too little") {
		t.Errorf("skip without a reason: %v", err)
	}
	s = script{Worth: 2, Clips: []scriptClip{{Line: 0, Text: "a"}, {Line: 1, Text: "b"}}}
	if _, ok := s.check(3, 3).(skipError); !ok {
		t.Error("a script rated under the minimum should skip")
	}
}

func TestSpecJSON(t *testing.T) {
	raw, _ := json.Marshal(Spec{Map: &Map{PinX: 1}, Clips: []Clip{{At: 70967, Words: []Word{{"Hi", 0, 1}}}}})
	for _, key := range []string{`"pinX":1`, `"at":70967`, `"words":[{"text":"Hi","start":0,"end":1}]`, `"hook"`} {
		if !bytes.Contains(raw, []byte(key)) {
			t.Errorf("missing %s in %s", key, raw)
		}
	}
	raw, _ = json.Marshal(Spec{})
	if bytes.Contains(raw, []byte(`"map"`)) {
		t.Error("no map should leave map out for the renderer's fallback")
	}
}

func TestMapBuild(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	var tile bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, tileSize, tileSize))
	for i := range img.Pix {
		img.Pix[i] = 200
	}
	img.Set(0, 0, color.RGBA{255, 0, 0, 255})
	png.Encode(&tile, img)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/search" {
			w.Write([]byte(`[{"lat":"41.1688674","lon":"-80.7600577"}]`))
			return
		}
		w.Write(tile.Bytes())
	}))
	defer srv.Close()
	m := newMapMaker(srv.Client())
	m.geocoder.URL = srv.URL + "/search"
	m.tileURL = srv.URL + "/{layer}/{z}/{y}/{x}"

	lat, lon, err := m.geocoder.Find(context.Background(), "100 Main St, Example City")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	x, y, err := m.build(context.Background(), dir, lat, lon)
	if err != nil {
		t.Fatal(err)
	}
	if x < 1024 || x > 1536 || y < 1024 || y > 1536 {
		t.Errorf("pin at %.0f,%.0f, want near the middle tile", x, y)
	}
	out, err := exec.Command("ffprobe", "-v", "error", "-show_entries", "stream=width,height", "-of", "csv=p=0", dir+"/map.png").Output()
	if err != nil || strings.TrimSpace(string(out)) != "2560,2560" {
		t.Errorf("map.png size %q (%v)", out, err)
	}
}
