// reel builds a captioned vertical video from an incident JSON file.
//
//	OPENAI_API_KEY=... go run ./cmd/reel make -in incident.json -out reel.mp4
//	go run ./cmd/reel render -job work/job -out reel.mp4
//	FB_PAGE_ID=... FB_PAGE_TOKEN=... go run ./cmd/reel post -video reel.mp4 -job work/job
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"incidentreel/internal/facebook"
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
		post := fs.Bool("post", false, "after render, post the MP4 as a Facebook Reel")
		desc := fs.String("desc", "", "Facebook caption (default: from reel.json)")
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
		if *post {
			if *out == "" {
				log.Fatal("make -post needs -out so there is an MP4 to upload")
			}
			caption := strings.TrimSpace(*desc)
			if caption == "" {
				caption = reel.FormatCaption(*spec)
			}
			if err := postReel(ctx, *out, caption); err != nil {
				log.Fatal(err)
			}
		}
	case "render":
		fs := flag.NewFlagSet("render", flag.ExitOnError)
		job := fs.String("job", "work/job", "folder with reel.json and wavs")
		out := fs.String("out", "out/reel.mp4", "output MP4")
		renderer := fs.String("renderer", "renderer", "Remotion project folder")
		post := fs.Bool("post", false, "after render, post the MP4 as a Facebook Reel")
		desc := fs.String("desc", "", "Facebook caption (default: from reel.json)")
		_ = fs.Parse(os.Args[2:])
		absRenderer, _ := filepath.Abs(*renderer)
		absJob, _ := filepath.Abs(*job)
		m := reel.NewMaker(reel.Options{RendererDir: absRenderer, WorkDir: filepath.Dir(absJob)})
		if err := m.RenderSpec(ctx, absJob, *out); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("video %s\n", *out)
		if *post {
			caption := strings.TrimSpace(*desc)
			if caption == "" {
				spec, err := reel.LoadSpec(filepath.Join(absJob, "reel.json"))
				if err != nil {
					log.Fatal(err)
				}
				caption = reel.FormatCaption(spec)
			}
			if err := postReel(ctx, *out, caption); err != nil {
				log.Fatal(err)
			}
		}
	case "post":
		fs := flag.NewFlagSet("post", flag.ExitOnError)
		video := fs.String("video", "", "MP4 to publish as a Reel")
		asVideo := fs.Bool("as-video", false, "publish as a Page video instead of a Reel")
		title := fs.String("title", "", "video title when using -as-video")
		message := fs.String("message", "", "text post body")
		desc := fs.String("desc", "", "caption for a photo or video (default for video: from -job)")
		job := fs.String("job", "", "job folder with reel.json, used for the caption")
		link := fs.String("link", "", "optional link on a text post")
		at := fs.String("at", "", "optional RFC3339 backdate (text, photo, or -as-video)")
		var photos stringList
		fs.Var(&photos, "photo", "image file to post (repeat for more than one)")
		_ = fs.Parse(os.Args[2:])
		when, err := parseWhen(*at)
		if err != nil {
			log.Fatal(err)
		}
		switch {
		case *video != "":
			caption := strings.TrimSpace(*desc)
			if caption == "" && *job != "" {
				spec, err := reel.LoadSpec(filepath.Join(*job, "reel.json"))
				if err != nil {
					log.Fatal(err)
				}
				caption = reel.FormatCaption(spec)
				if *title == "" {
					*title = spec.Title
				}
			}
			if *asVideo {
				if err := postPageVideo(ctx, *video, *title, caption, when); err != nil {
					log.Fatal(err)
				}
			} else {
				if !when.IsZero() {
					log.Fatal("Reels cannot be backdated; use -as-video -at ...")
				}
				if err := postReel(ctx, *video, caption); err != nil {
					log.Fatal(err)
				}
			}
		case len(photos) > 0:
			if err := postPhotos(ctx, firstNonEmpty(*desc, *message), photos, when); err != nil {
				log.Fatal(err)
			}
		case strings.TrimSpace(*message) != "":
			if err := postText(ctx, *message, *link, when); err != nil {
				log.Fatal(err)
			}
		default:
			log.Fatal("post needs -video, -photo, or -message")
		}
	default:
		usage()
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: reel make -in incident.json [-out reel.mp4] [-post]")
	fmt.Fprintln(os.Stderr, "       reel render -job work/job [-out reel.mp4] [-post]")
	fmt.Fprintln(os.Stderr, "       reel post -video reel.mp4 [-job work/job] [-desc caption]")
	fmt.Fprintln(os.Stderr, "       reel post -message \"text\"")
	fmt.Fprintln(os.Stderr, "       reel post -photo photo.jpg [-desc caption]")
	os.Exit(2)
}

func postReel(ctx context.Context, path, description string) error {
	fb, err := facebook.FromEnv()
	if err != nil {
		return err
	}
	videoID, err := fb.PostReel(ctx, path, description)
	if err != nil {
		return err
	}
	waitCtx, cancel := context.WithTimeout(ctx, 6*time.Minute)
	defer cancel()
	st, err := fb.WaitPublished(waitCtx, videoID, true)
	if err != nil {
		return fmt.Errorf("reel %s uploaded, publish wait: %w", videoID, err)
	}
	fmt.Printf("posted reel https://www.facebook.com/reel/%s/\n", videoID)
	if st.PostID != "" {
		fmt.Printf("post %s\n", st.PostID)
	}
	return nil
}

func postPageVideo(ctx context.Context, path, title, description string, when time.Time) error {
	fb, err := facebook.FromEnv()
	if err != nil {
		return err
	}
	videoID, err := fb.UploadVideo(ctx, path, title, description, when)
	if err != nil {
		return err
	}
	waitCtx, cancel := context.WithTimeout(ctx, 6*time.Minute)
	defer cancel()
	st, err := fb.WaitPublished(waitCtx, videoID, false)
	if err != nil {
		return fmt.Errorf("video %s uploaded, publish wait: %w", videoID, err)
	}
	fmt.Printf("posted video %s\n", videoID)
	if st.PostID != "" {
		fmt.Printf("post %s\n", st.PostID)
	}
	return nil
}

func postText(ctx context.Context, message, link string, when time.Time) error {
	fb, err := facebook.FromEnv()
	if err != nil {
		return err
	}
	id, err := fb.CreatePostAt(ctx, message, link, when)
	if err != nil {
		return err
	}
	fmt.Printf("posted %s\n", id)
	return nil
}

func postPhotos(ctx context.Context, message string, paths []string, when time.Time) error {
	fb, err := facebook.FromEnv()
	if err != nil {
		return err
	}
	photos := make([][]byte, 0, len(paths))
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		photos = append(photos, b)
	}
	id, err := fb.CreatePhotoPostAt(ctx, message, photos, paths, when)
	if err != nil {
		return err
	}
	fmt.Printf("posted %s\n", id)
	return nil
}

func parseWhen(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, nil
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}, fmt.Errorf("-at must be RFC3339, e.g. 2026-11-30T19:42:00-05:00")
	}
	return t, nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

type stringList []string

func (s *stringList) String() string { return strings.Join(*s, ",") }
func (s *stringList) Set(v string) error {
	*s = append(*s, v)
	return nil
}
