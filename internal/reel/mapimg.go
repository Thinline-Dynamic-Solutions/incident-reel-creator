package reel

import (
	"bytes"
	"context"
	"fmt"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

const (
	mapZoom  = 16
	mapTiles = 10
	tileSize = 256
)

const (
	imageryLayer = "USGSImageryOnly"
	mapCredit    = "USDA, USGS The National Map"
)

type mapMaker struct {
	http        *http.Client
	geocoder    *Geocoder
	tileURL     string
	concurrency int
}

func newMapMaker(hc *http.Client) *mapMaker {
	return &mapMaker{
		http:        hc,
		geocoder:    NewGeocoder(hc),
		tileURL:     "https://basemap.nationalmap.gov/arcgis/rest/services/{layer}/MapServer/tile/{z}/{y}/{x}",
		concurrency: 8,
	}
}

func (m *mapMaker) build(ctx context.Context, dir string, lat, lon float64) (pinX, pinY float64, err error) {
	n := math.Exp2(mapZoom)
	fx := (lon + 180) / 360 * n
	fy := (1 - math.Asinh(math.Tan(lat*math.Pi/180))/math.Pi) / 2 * n
	x0, y0 := int(fx)-mapTiles/2, int(fy)-mapTiles/2

	tiles := filepath.Join(dir, "tiles")
	if err := os.MkdirAll(tiles, 0o755); err != nil {
		return 0, 0, err
	}
	defer os.RemoveAll(tiles)

	type job struct {
		layer, path string
		x, y        int
	}
	jobs := make(chan job)
	errs := make(chan error, 1)
	var wg sync.WaitGroup
	for range m.concurrency {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				r := strings.NewReplacer("{layer}", j.layer, "{z}", strconv.Itoa(mapZoom), "{y}", strconv.Itoa(j.y), "{x}", strconv.Itoa(j.x))
				body, err := get(ctx, m.http, r.Replace(m.tileURL), "", m.geocoder.Agent)
				if err == nil {
					err = os.WriteFile(j.path, body, 0o644)
				}
				if err != nil {
					select {
					case errs <- err:
					default:
					}
				}
			}
		}()
	}
	var paths []string
	for y := range mapTiles {
		for x := range mapTiles {
			p := filepath.Join(tiles, fmt.Sprintf("%d_%d", x, y))
			paths = append(paths, p)
			jobs <- job{imageryLayer, p, x0 + x, y0 + y}
		}
	}
	close(jobs)
	wg.Wait()
	select {
	case err := <-errs:
		return 0, 0, fmt.Errorf("map tiles: %w", err)
	default:
	}

	layout := make([]string, 0, mapTiles*mapTiles)
	for y := range mapTiles {
		for x := range mapTiles {
			layout = append(layout, fmt.Sprintf("%d_%d", x*tileSize, y*tileSize))
		}
	}
	args := []string{"-v", "error", "-y"}
	for _, p := range paths {
		args = append(args, "-i", p)
	}
	args = append(args, "-filter_complex",
		fmt.Sprintf("xstack=inputs=%d:layout=%s,eq=brightness=-0.12:saturation=0.75", mapTiles*mapTiles, strings.Join(layout, "|")),
		"-frames:v", "1", filepath.Join(dir, "map.png"))
	if err := ffmpeg(ctx, args...); err != nil {
		return 0, 0, err
	}
	return (fx - float64(x0)) * tileSize, (fy - float64(y0)) * tileSize, nil
}

func ffmpeg(ctx context.Context, args ...string) error {
	if msg, err := exec.CommandContext(ctx, "ffmpeg", args...).CombinedOutput(); err != nil {
		return fmt.Errorf("ffmpeg: %v: %s", err, bytes.TrimSpace(msg))
	}
	return nil
}
