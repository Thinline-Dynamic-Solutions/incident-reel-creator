package reel

import (
	"cmp"
	"fmt"
	"strings"
	"time"
)

const scriptPrompt = `You produce a short vertical scanner-audio video ("Reel") from radio traffic about one incident.
You get the incident and its numbered radio transmissions (speech-to-text, with errors). The source may be police, fire, EMS, or any mix.

Pick the transmissions that tell the story from start to finish: the dispatch with the details, the turning points from units on scene, and how it ended. For a long incident (a standoff, a search, a working fire), spread the picks over the whole timeline rather than spending them all on the first minutes, and always include the transmissions that give the result: someone in custody, a patient transported, the fire out, a person found. Routine traffic after the result (clearing, evidence, paperwork) only matters if nothing better is left.
Leave out unit-number-only calls, bare acknowledgements ("copy", "go ahead", "10-4"), plate and license checks, and lines that are mostly a person's details (a name being run, a date of birth, a phone or Social Security number).
A transmission that matters to the story can stay even if it says a private person's name in passing: list that name in "redact" exactly as it appears in the transcript, and it will be muted. Never keep a line for a date of birth, phone, Social Security or ID number.
"15" or "10-15" means a prisoner in custody ("male 15" = a male in custody).
Keep their total spoken length under about 70 seconds; each transmission lists its words, and radio speech runs about 2.7 words a second. Keep them in time order.

For each picked transmission give:
- "line": its number.
- "text": what was said, cleaned up for captions: fix speech-to-text mistakes using the other lines and the incident (street and business names, "en route", "relieved"), normal capitalization and punctuation, digits for numbers. Keep the speaker's words and meaning; drop "uh"/"um" and radio codes that mean nothing to the public, but say "in custody" for a 15. Write "[name]" in place of any private person's name.
- "redact": the private people's names said in it, each exactly as in the transcript, or an empty list.
- "speaker": "Dispatch" for the dispatcher. A unit only when the line makes clear who is talking ("64 to 60" means 64 is talking): "Unit 64", "Engine 2", "Medic 1". Otherwise "Officer" for police or "Firefighter" for fire/EMS.
- "kind": "dispatch", "unit" (a named unit), or "officer" (an unnamed officer or firefighter).
- "priority": 1 for what the story can't do without (the first dispatch with the details, the result), 2 for turning points, 3 for color. Lower priorities are cut first if the video runs long.

Also write:
- "hook": the opening headline, at most 48 characters, the most gripping true fact. No names, nothing the radio didn't say, no clickbait.
- "badge": 1 to 3 words naming the incident type (e.g. "Shots reported", "House fire", "Injury crash").
- "title": a plain title, at most 60 characters.
- "place": where, at most 34 characters.
- "geocode": a street address, intersection or street name a map search can find, including the city/region if given, or "" if the radio never says where.
- "outcome": how it ended in at most 120 characters, from the radio only. Lead with the result that matters, not units clearing.
- "summary": 2 to 4 plain sentences telling the whole incident, start to result, from the radio only. Same privacy rules: no private names, dates of birth, plates, phone or ID numbers; block-level addresses for homes.
- "arrest": true when the radio says someone was arrested, taken into custody (a "15"), or detained.
- "worth": how good a video this makes, 1 to 5. 5: a story people would stop scrolling for. 3: something real happens and you can hear it unfold. 1: nothing happens on the radio.
- "skip": true when fewer than two transmissions are worth hearing, with "reason". Otherwise false and "".`

func scriptSchema() map[string]any {
	str := map[string]any{"type": "string"}
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"skip", "reason", "hook", "badge", "title", "place", "geocode", "outcome", "summary", "arrest", "worth", "clips"},
		"properties": map[string]any{
			"skip": map[string]any{"type": "boolean"}, "reason": str,
			"hook": str, "badge": str, "title": str, "place": str, "geocode": str, "outcome": str, "summary": str,
			"worth":  map[string]any{"type": "integer", "enum": []int{1, 2, 3, 4, 5}},
			"arrest": map[string]any{"type": "boolean"},
			"clips": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type":                 "object",
					"additionalProperties": false,
					"required":             []string{"line", "text", "speaker", "kind", "priority", "redact"},
					"properties": map[string]any{
						"line": map[string]any{"type": "integer"}, "text": str, "speaker": str,
						"kind":     map[string]any{"type": "string", "enum": []string{"dispatch", "unit", "officer"}},
						"priority": map[string]any{"type": "integer", "enum": []int{1, 2, 3}},
						"redact":   map[string]any{"type": "array", "items": str},
					},
				},
			},
		},
	}
}

type script struct {
	Skip    bool         `json:"skip"`
	Reason  string       `json:"reason"`
	Hook    string       `json:"hook"`
	Badge   string       `json:"badge"`
	Title   string       `json:"title"`
	Place   string       `json:"place"`
	Geocode string       `json:"geocode"`
	Outcome string       `json:"outcome"`
	Summary string       `json:"summary"`
	Worth   int          `json:"worth"`
	Arrest  bool         `json:"arrest"`
	Clips   []scriptClip `json:"clips"`
}

type scriptClip struct {
	Line     int      `json:"line"`
	Text     string   `json:"text"`
	Speaker  string   `json:"speaker"`
	Kind     string   `json:"kind"`
	Priority int      `json:"priority"`
	Redact   []string `json:"redact"`
}

func scriptInput(inc Incident, lines []Transmission, loc *time.Location) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Incident: %s\nType: %s (%s)\nLocation: %s\nCity: %s\nSummary: %s\nOutcome: %s\n\nTransmissions:\n",
		inc.Title, inc.Nature, inc.Category, inc.Location, inc.City, inc.Summary, inc.Outcome)
	for i, c := range lines {
		fmt.Fprintf(&b, "[%d] %s (%d words) %s\n", i, c.StartedAt.In(loc).Format("3:04:05 PM"),
			len(strings.Fields(c.Transcript)), c.Transcript)
	}
	return b.String()
}

func (s *script) check(lines, minWorth int) error {
	if s.Skip {
		return skipError(cmp.Or(strings.TrimSpace(s.Reason), "the AI found too little worth hearing"))
	}
	if minWorth > 0 && s.Worth < minWorth {
		return skipError(fmt.Sprintf("rated %d of 5 as a video: %s", s.Worth, cmp.Or(strings.TrimSpace(s.Reason), "not much happens")))
	}
	seen := map[int]bool{}
	var clips []scriptClip
	for _, c := range s.Clips {
		if c.Line < 0 || c.Line >= lines || seen[c.Line] || strings.TrimSpace(c.Text) == "" {
			continue
		}
		seen[c.Line] = true
		clips = append(clips, c)
	}
	if len(clips) < 2 {
		return skipError("fewer than two usable transmissions")
	}
	s.Clips = clips
	return nil
}
