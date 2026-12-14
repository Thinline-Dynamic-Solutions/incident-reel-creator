package reel

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// cleanAudio turns a raw transmission into normalized 48 kHz stereo WAV with less hiss.
func cleanAudio(ctx context.Context, in, out string) error {
	cmd := exec.CommandContext(ctx, "ffmpeg", "-v", "error", "-y", "-i", in,
		"-af", "highpass=f=250,lowpass=f=3800,afftdn=nf=-25,acompressor=threshold=-20dB:ratio=3:attack=5:release=80,loudnorm=I=-15:TP=-1.5,aresample=48000",
		"-ac", "2", out)
	if msg, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("ffmpeg %s: %v: %s", filepath.Base(in), err, bytes.TrimSpace(msg))
	}
	return nil
}

func duration(ctx context.Context, path string) (float64, error) {
	out, err := exec.CommandContext(ctx, "ffprobe", "-v", "error", "-show_entries", "format=duration",
		"-of", "csv=p=0", path).Output()
	if err != nil {
		return 0, fmt.Errorf("ffprobe %s: %w", filepath.Base(path), err)
	}
	return strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
}

// whisper transcribes a clip with OpenAI's Whisper for word timings.
type whisper struct {
	key  string
	http *http.Client
	url  string
}

func newWhisper(key string) *whisper {
	return &whisper{key: key, http: &http.Client{Timeout: 2 * time.Minute}, url: "https://api.openai.com/v1/audio/transcriptions"}
}

func (w *whisper) words(ctx context.Context, path string) ([]Word, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, err := mw.CreateFormFile("file", filepath.Base(path))
	if err != nil {
		return nil, err
	}
	if _, err := io.Copy(fw, f); err != nil {
		return nil, err
	}
	for k, v := range map[string]string{
		"model": "whisper-1", "language": "en", "response_format": "verbose_json",
		"timestamp_granularities[]": "word", "prompt": "Emergency radio dispatch. Police, fire, EMS.",
	} {
		mw.WriteField(k, v)
	}
	mw.Close()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, w.url, &body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+w.key)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	resp, err := w.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return nil, fmt.Errorf("whisper: %s: %s", resp.Status, bytes.TrimSpace(msg))
	}
	var out struct {
		Words []struct {
			Word  string  `json:"word"`
			Start float64 `json:"start"`
			End   float64 `json:"end"`
		} `json:"words"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("whisper: %w", err)
	}
	words := make([]Word, len(out.Words))
	for i, x := range out.Words {
		words[i] = Word{Text: x.Word, Start: x.Start, End: x.End}
	}
	return words, nil
}
