package reel

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// Geocoder looks places up with a Nominatim-compatible /search endpoint.
type Geocoder struct {
	HTTP    *http.Client
	URL     string
	Key     string
	Viewbox string // optional west,north,east,south
	Agent   string
}

func NewGeocoder(hc *http.Client) *Geocoder {
	return &Geocoder{HTTP: hc, URL: "https://nominatim.openstreetmap.org/search", Agent: "incident-reel-creator/1.0"}
}

func (g *Geocoder) Find(ctx context.Context, q string) (lat, lon float64, err error) {
	v := url.Values{"q": {q}, "format": {"json"}, "limit": {"1"}}
	if g.Viewbox != "" {
		v.Set("viewbox", g.Viewbox)
		v.Set("bounded", "1")
	}
	body, err := get(ctx, g.HTTP, g.URL+"?"+v.Encode(), g.Key, g.Agent)
	if err != nil {
		return 0, 0, err
	}
	var raw []struct {
		Lat string `json:"lat"`
		Lon string `json:"lon"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return 0, 0, fmt.Errorf("geocode: %w", err)
	}
	if len(raw) == 0 {
		return 0, 0, fmt.Errorf("geocode: nothing found for %q", q)
	}
	lat, err1 := strconv.ParseFloat(raw[0].Lat, 64)
	lon, err2 := strconv.ParseFloat(raw[0].Lon, 64)
	if err1 != nil || err2 != nil {
		return 0, 0, fmt.Errorf("geocode: bad coordinates")
	}
	return lat, lon, nil
}

func get(ctx context.Context, hc *http.Client, u, key, agent string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	if agent == "" {
		agent = "incident-reel-creator/1.0"
	}
	req.Header.Set("User-Agent", agent)
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", strings.Split(u, "?")[0], resp.Status)
	}
	return body, nil
}
