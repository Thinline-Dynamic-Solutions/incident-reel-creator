// reel builds a captioned vertical video from an incident JSON file.
//
//	OPENAI_API_KEY=... go run ./cmd/reel make -in incident.json -out reel.mp4
//	go run ./cmd/reel render -job work/job -out reel.mp4
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"incidentreel/internal/reel"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	switch os.Args[1] {
	case "make":
		fs := flag.NewFlagSet("make", flag.ExitOnError)
		in := fs.String("in", "", "incident JSON file")
		out := fs.String("out", "out/reel.mp4", "output MP4 (empty to only write work/job)")
		work := fs.String("work", "work", "working folder")
		renderer := fs.String("renderer", "renderer", "Remotion project folder")
		minWorth := fs.Int("min-worth", 0, "skip if the AI rates the video below this (0 = don't skip)")
		minLines := fs.Int("min-lines", 2, "minimum transcribed transmissions")
		requireArrest := fs.Bool("require-arrest", false, "skip unless the radio says someone was arrested")
		model := fs.String("model", os.Getenv("OPENAI_MODEL"), "OpenAI chat model")
		_ = fs.Parse(os.Args[2:])
		if *in == "" {
			log.Fatal("make needs -in incident.json")
		}
		absRenderer, _ := filepath.Abs(*renderer)
		m := reel.NewMaker(reel.Options{
			OpenAIKey:     os.Getenv("OPENAI_API_KEY"),
			OpenAIModel:   *model,
			WorkDir:       *work,
			RendererDir:   absRenderer,
			MinWorth:      *minWorth,
			MinLines:      *minLines,
			RequireArrest: *requireArrest,
			GeocodeURL:    os.Getenv("GEOCODE_URL"),
			GeocodeKey:    os.Getenv("GEOCODE_API_KEY"),
		})
		spec, err := m.Build(ctx, *in, *out)
		if err != nil {
			if reel.IsSkip(err) {
				log.Fatalf("skip: %v", err)
			}
			log.Fatal(err)
		}
		fmt.Printf("wrote %s (%d clips)\n", filepath.Join(*work, "job", "reel.json"), len(spec.Clips))
		if *out != "" {
			fmt.Printf("video %s\n", *out)
		}
	case "render":
		fs := flag.NewFlagSet("render", flag.ExitOnError)
		job := fs.String("job", "work/job", "folder with reel.json and wavs")
		out := fs.String("out", "out/reel.mp4", "output MP4")
		renderer := fs.String("renderer", "renderer", "Remotion project folder")
		_ = fs.Parse(os.Args[2:])
		absRenderer, _ := filepath.Abs(*renderer)
		absJob, _ := filepath.Abs(*job)
		m := reel.NewMaker(reel.Options{RendererDir: absRenderer, WorkDir: filepath.Dir(absJob)})
		if err := m.RenderSpec(ctx, absJob, *out); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("video %s\n", *out)
	default:
		usage()
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: reel make -in incident.json [-out reel.mp4] | reel render -job work/job [-out reel.mp4]")
	os.Exit(2)
}
