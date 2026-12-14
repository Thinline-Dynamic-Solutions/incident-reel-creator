// Package reel turns a set of radio transmissions into a captioned vertical
// video. It has no database and no product branding: you give it an Incident
// (title, place, transcripts, audio files), it writes reel.json plus cleaned
// WAV clips, and Remotion renders the MP4. Posting is a separate command.
package reel

// Spec is reel.json, read by the Remotion project in renderer/.
type Spec struct {
	Dir       string     `json:"dir"`
	Badge     string     `json:"badge"`
	Category  string     `json:"category"`
	Hook      string     `json:"hook"`
	Title     string     `json:"title"`
	Place     string     `json:"place"`
	City      string     `json:"city"`
	Date      string     `json:"date"`
	Outcome   string     `json:"outcome"`
	Status    string     `json:"status"`
	Map       *Map       `json:"map,omitempty"`
	Clips     []Clip     `json:"clips"`
	Condensed *Condensed `json:"condensed,omitempty"`
	Brand     *Brand     `json:"brand,omitempty"`
	// Summary is the script's retelling of the whole incident, for captions/posts.
	Summary string `json:"summary,omitempty"`
}

type Brand struct {
	Name    string `json:"name,omitempty"`
	Tagline string `json:"tagline,omitempty"`
	Logo    string `json:"logo,omitempty"`
	CTA     string `json:"cta,omitempty"`
	Footer  string `json:"footer,omitempty"`
}

type Condensed struct {
	Transmissions int `json:"transmissions"`
	Minutes       int `json:"minutes"`
}

type Map struct {
	Src    string  `json:"src"`
	Width  int     `json:"width"`
	Height int     `json:"height"`
	PinX   float64 `json:"pinX"`
	PinY   float64 `json:"pinY"`
	Credit string  `json:"credit"`
}

type Clip struct {
	Src      string  `json:"src"`
	Speaker  string  `json:"speaker"`
	Kind     string  `json:"kind"`
	At       int     `json:"at"`
	Duration float64 `json:"duration"`
	Words    []Word  `json:"words"`
	Priority int     `json:"-"`
}

type Word struct {
	Text  string  `json:"text"`
	Start float64 `json:"start"`
	End   float64 `json:"end"`
}
