package reel

import (
	"encoding/json"
	"os"
	"strings"
)

// FormatCaption builds a plain Page caption from reel.json.
// Title, place, and the model's summary. No product branding unless Brand.Footer is set.
func FormatCaption(spec Spec) string {
	var b strings.Builder
	title := strings.TrimSpace(spec.Title)
	if title == "" {
		title = strings.TrimSpace(spec.Hook)
	}
	if title != "" {
		b.WriteString(title)
		b.WriteByte('\n')
	}
	place := strings.TrimSpace(spec.Place)
	city := strings.TrimSpace(spec.City)
	switch {
	case place != "" && city != "" && !strings.Contains(strings.ToLower(place), strings.ToLower(city)):
		b.WriteString(place)
		b.WriteString(", ")
		b.WriteString(city)
		b.WriteByte('\n')
	case place != "":
		b.WriteString(place)
		b.WriteByte('\n')
	case city != "":
		b.WriteString(city)
		b.WriteByte('\n')
	}
	if spec.Date != "" {
		b.WriteString(spec.Date)
		b.WriteByte('\n')
	}
	if sum := strings.TrimSpace(spec.Summary); sum != "" {
		b.WriteByte('\n')
		b.WriteString(sum)
		b.WriteByte('\n')
	} else if out := strings.TrimSpace(spec.Outcome); out != "" {
		b.WriteByte('\n')
		b.WriteString(out)
		b.WriteByte('\n')
	}
	if spec.Brand != nil {
		if foot := strings.TrimSpace(spec.Brand.Footer); foot != "" {
			b.WriteByte('\n')
			b.WriteString(foot)
			b.WriteByte('\n')
		} else if cta := strings.TrimSpace(spec.Brand.CTA); cta != "" {
			b.WriteByte('\n')
			b.WriteString(cta)
			b.WriteByte('\n')
		}
	}
	return strings.TrimSpace(b.String())
}

// LoadSpec reads a reel.json file.
func LoadSpec(path string) (Spec, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Spec{}, err
	}
	var spec Spec
	if err := json.Unmarshal(raw, &spec); err != nil {
		return Spec{}, err
	}
	return spec, nil
}
