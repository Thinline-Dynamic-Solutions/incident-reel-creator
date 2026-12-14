package reel

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
	_ "time/tzdata"
)

// Options control a build. Render may be nil, in which case the creator
// writes the folder and skips the MP4 (useful if you plug in another renderer).
type Options struct {
	OpenAIKey   string
	OpenAIModel string
	WorkDir     string
	RendererDir string // path to renderer/ (Remotion project)
	MaxLength   float64
	MinLines    int
	MinWorth    int
	RequireArrest bool
	GeocodeURL  string
	GeocodeKey  string
	Render      func(ctx context.Context, jobDir, specURL string) error
}

// Maker builds reels from Incident JSON. No database.
type Maker struct {
	opt     Options
	ai      *OpenAI
	whisper *whisper
	maps    *mapMaker
}

func NewMaker(opt Options) *Maker {
	if opt.MaxLength <= 0 {
		opt.MaxLength = 88
	}
	if opt.MinLines <= 0 {
		opt.MinLines = 2
	}
	if opt.WorkDir == "" {
		opt.WorkDir = "work"
	}
	m := &Maker{opt: opt, whisper: newWhisper(opt.OpenAIKey), maps: newMapMaker(&http.Client{Timeout: 30 * time.Second})}
	if opt.OpenAIKey != "" {
		m.ai = NewOpenAI(opt.OpenAIKey, opt.OpenAIModel)
	}
	if opt.GeocodeURL != "" {
		m.maps.geocoder.URL = opt.GeocodeURL
		m.maps.geocoder.Key = opt.GeocodeKey
	}
	if opt.Render == nil && opt.RendererDir != "" {
		opt.Render = remotionRender(opt.RendererDir)
		m.opt.Render = opt.Render
	}
	return m
}

// Build writes a job folder from an incident JSON file and optionally renders MP4.
func (m *Maker) Build(ctx context.Context, incidentPath, outMP4 string) (*Spec, error) {
	inc, base, err := loadIncident(incidentPath)
	if err != nil {
		return nil, err
	}
	loc := time.UTC
	if tz := cmp.Or(inc.Timezone, "America/New_York"); tz != "" {
		if l, err := time.LoadLocation(tz); err == nil {
			loc = l
		}
	}
	if inc.Viewbox != "" {
		m.maps.geocoder.Viewbox = inc.Viewbox
	}

	job := "job"
	dir := filepath.Join(m.opt.WorkDir, job)
	if err := os.RemoveAll(dir); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}

	spec, err := m.spec(ctx, dir, inc, base, loc)
	if err != nil {
		return nil, err
	}
	raw, _ := json.MarshalIndent(spec, "", " ")
	if err := os.WriteFile(filepath.Join(dir, "reel.json"), raw, 0o644); err != nil {
		return spec, err
	}
	if m.opt.Render == nil || outMP4 == "" {
		return spec, nil
	}
	if err := m.stageRenderer(dir); err != nil {
		return spec, err
	}
	if err := m.opt.Render(ctx, dir, "incidents/"+job+"/reel.json"); err != nil {
		return spec, err
	}
	src := filepath.Join(dir, "out", "reel.mp4")
	if outMP4 != src {
		in, err := os.Open(src)
		if err != nil {
			return spec, err
		}
		defer in.Close()
		if err := os.MkdirAll(filepath.Dir(outMP4), 0o755); err != nil {
			return spec, err
		}
		out, err := os.Create(outMP4)
		if err != nil {
			return spec, err
		}
		_, err = io.Copy(out, in)
		out.Close()
		if err != nil {
			return spec, err
		}
	}
	return spec, nil
}

// RenderSpec renders an already-built job folder that contains reel.json.
func (m *Maker) RenderSpec(ctx context.Context, jobDir, outMP4 string) error {
	if m.opt.Render == nil {
		return fmt.Errorf("no renderer configured")
	}
	if err := m.stageRenderer(jobDir); err != nil {
		return err
	}
	job := filepath.Base(jobDir)
	if err := m.opt.Render(ctx, jobDir, "incidents/"+job+"/reel.json"); err != nil {
		return err
	}
	if outMP4 == "" {
		return nil
	}
	in, err := os.Open(filepath.Join(jobDir, "out", "reel.mp4"))
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(outMP4), 0o755); err != nil {
		return err
	}
	out, err := os.Create(outMP4)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	out.Close()
	return err
}

func loadIncident(path string) (Incident, string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Incident{}, "", err
	}
	var inc Incident
	if err := json.Unmarshal(raw, &inc); err != nil {
		return Incident{}, "", err
	}
	return inc, filepath.Dir(path), nil
}

func (m *Maker) spec(ctx context.Context, dir string, inc Incident, base string, loc *time.Location) (*Spec, error) {
	if m.ai == nil {
		return nil, fmt.Errorf("OPENAI_API_KEY is required to pick clips and write captions")
	}
	var lines []Transmission
	for _, c := range inc.Transmissions {
		if strings.TrimSpace(c.Transcript) != "" {
			lines = append(lines, c)
		}
	}
	if len(lines) < max(2, m.opt.MinLines) {
		return nil, skipError(fmt.Sprintf("only %d transcribed transmissions", len(lines)))
	}
	var s script
	if err := m.ai.Complete(ctx, scriptPrompt, scriptInput(inc, lines, loc), scriptSchema(), &s); err != nil {
		return nil, fmt.Errorf("script: %w", err)
	}
	if err := s.check(len(lines), m.opt.MinWorth); err != nil {
		return nil, err
	}
	if m.opt.RequireArrest && !s.Arrest {
		return nil, skipError("no arrest on the radio")
	}
	sort.Slice(s.Clips, func(i, j int) bool { return s.Clips[i].Line < s.Clips[j].Line })

	job := filepath.Base(dir)
	rel := "incidents/" + job
	started := inc.StartedAt
	if started.IsZero() && len(lines) > 0 {
		started = lines[0].StartedAt
	}
	spec := &Spec{
		Dir: rel, Badge: s.Badge, Category: cmp.Or(inc.Category, "community"), Hook: s.Hook,
		Title: cmp.Or(s.Title, inc.Title), Place: cmp.Or(s.Place, inc.Location), City: inc.City,
		Date:    started.In(loc).Format("Mon, Jan 2"),
		Outcome: cmp.Or(s.Outcome, inc.Outcome), Status: "Cleared",
		Summary: strings.TrimSpace(s.Summary),
		Brand:   inc.Brand,
	}
	for k, sc := range s.Clips {
		call := lines[sc.Line]
		name := fmt.Sprintf("%03d", k)
		srcAudio := call.Audio
		if srcAudio == "" {
			return nil, fmt.Errorf("transmission %d has no audio path", sc.Line)
		}
		if !filepath.IsAbs(srcAudio) {
			srcAudio = filepath.Join(base, srcAudio)
		}
		rawPath := filepath.Join(dir, name+".raw")
		if err := copyFile(srcAudio, rawPath); err != nil {
			return nil, err
		}
		wav := filepath.Join(dir, name+".wav")
		if err := cleanAudio(ctx, rawPath, wav); err != nil {
			return nil, err
		}
		os.Remove(rawPath)
		d, err := duration(ctx, wav)
		if err != nil {
			return nil, err
		}
		heard, err := m.whisper.words(ctx, wav)
		if err != nil {
			log.Printf("clip %d whisper: %v (captions spread evenly)", k, err)
		}
		if len(sc.Redact) > 0 {
			if err := m.redact(ctx, wav, sc.Redact, heard); err != nil {
				log.Printf("clip %d left out: %v", k, err)
				os.Remove(wav)
				continue
			}
		}
		lt := call.StartedAt.In(loc)
		spec.Clips = append(spec.Clips, Clip{
			Src: rel + "/" + name + ".wav", Speaker: sc.Speaker, Kind: sc.Kind,
			At:       lt.Hour()*3600 + lt.Minute()*60 + lt.Second(),
			Duration: d, Words: align(sc.Text, heard, d), Priority: sc.Priority,
		})
	}
	picked := len(spec.Clips)
	spec.Clips = fit(spec.Clips, m.opt.MaxLength)
	if len(spec.Clips) < 2 {
		return nil, skipError("the picked transmissions don't fit in one Reel")
	}
	span := time.Duration(0)
	if len(lines) > 1 {
		span = lines[len(lines)-1].StartedAt.Sub(lines[0].StartedAt)
	}
	if len(spec.Clips) < picked || span >= 15*time.Minute {
		spec.Condensed = &Condensed{Transmissions: len(lines), Minutes: int(span.Round(time.Minute) / time.Minute)}
	}
	if q := strings.TrimSpace(s.Geocode); q != "" {
		if lat, lon, err := m.maps.geocoder.Find(ctx, q); err != nil {
			log.Printf("%v (no map)", err)
		} else if x, y, err := m.maps.build(ctx, dir, lat, lon); err != nil {
			log.Printf("%v (no map)", err)
		} else {
			side := mapTiles * tileSize
			spec.Map = &Map{Src: rel + "/map.png", Width: side, Height: side, PinX: x, PinY: y, Credit: mapCredit}
		}
	}
	return spec, nil
}

func (m *Maker) redact(ctx context.Context, wav string, names []string, heard []Word) error {
	spans, err := locate(names, heard)
	if err != nil {
		return err
	}
	if err := mute(ctx, wav, spans); err != nil {
		return err
	}
	again, err := m.whisper.words(ctx, wav)
	if err != nil {
		return fmt.Errorf("checking the muted clip: %w", err)
	}
	if said(names, again) {
		return fmt.Errorf("a name can still be heard after muting")
	}
	return nil
}

const (
	planLead      = 0.45
	planGap       = 0.3
	planCard      = 1.0
	planCardAfter = 120
	planTail      = 0.4 + 4.8 + 3.4
)

func length(clips []Clip) float64 {
	t := planLead + planTail
	for i, c := range clips {
		if i > 0 {
			prev := clips[i-1]
			t += planGap
			if float64(c.At-prev.At)-prev.Duration >= planCardAfter {
				t += planCard
			}
		}
		t += c.Duration
	}
	return t
}

func fit(clips []Clip, limit float64) []Clip {
	clips = slices.Clone(clips)
	for length(clips) > limit && len(clips) > 2 {
		drop := 1
		for i := 2; i < len(clips); i++ {
			c, d := clips[i], clips[drop]
			if rank(c) > rank(d) || rank(c) == rank(d) && c.Duration > d.Duration {
				drop = i
			}
		}
		clips = slices.Delete(clips, drop, drop+1)
	}
	if length(clips) > limit {
		return nil
	}
	return clips
}

func rank(c Clip) int {
	if c.Priority < 1 || c.Priority > 3 {
		return 3
	}
	return c.Priority
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	return err
}

func (m *Maker) stageRenderer(jobDir string) error {
	if m.opt.RendererDir == "" {
		return nil
	}
	job := filepath.Base(jobDir)
	dst := filepath.Join(m.opt.RendererDir, "public", "incidents", job)
	if err := os.RemoveAll(dst); err != nil {
		return err
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	entries, err := os.ReadDir(jobDir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if err := copyFile(filepath.Join(jobDir, e.Name()), filepath.Join(dst, e.Name())); err != nil {
			return err
		}
	}
	return nil
}

func remotionRender(rendererDir string) func(context.Context, string, string) error {
	return func(ctx context.Context, jobDir, specURL string) error {
		outDir := filepath.Join(jobDir, "out")
		if err := os.MkdirAll(outDir, 0o755); err != nil {
			return err
		}
		out := filepath.Join(outDir, "reel.mp4")
		cmd := exec.CommandContext(ctx, "npx", "remotion", "render", "src/index.ts", "IncidentReel", out,
			"--props", fmt.Sprintf(`{"specUrl":%q}`, specURL),
			"--crf=18", "--audio-bitrate=192k", "--log=error")
		cmd.Dir = rendererDir
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("remotion render: %w", err)
		}
		return nil
	}
}

var space = regexp.MustCompile(`\s+`)

func tail(s string, n int) string {
	s = space.ReplaceAllString(strings.TrimSpace(s), " ")
	if len(s) > n {
		return "…" + s[len(s)-n:]
	}
	return s
}
