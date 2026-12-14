package reel

import "time"

// Incident is everything the creator needs. There is no database.
// Audio paths are relative to the incident JSON file, or absolute.
type Incident struct {
	Title         string         `json:"title"`
	Nature        string         `json:"nature"`
	Category      string         `json:"category"`
	Location      string         `json:"location"`
	City          string         `json:"city"`
	Timezone      string         `json:"timezone,omitempty"` // IANA, default America/New_York
	Summary       string         `json:"summary,omitempty"`
	Outcome       string         `json:"outcome,omitempty"`
	StartedAt     time.Time      `json:"startedAt"`
	Brand         *Brand         `json:"brand,omitempty"`
	Viewbox       string         `json:"viewbox,omitempty"` // optional OSM viewbox: west,north,east,south
	Transmissions []Transmission `json:"transmissions"`
}

// Transmission is one radio clip.
type Transmission struct {
	StartedAt  time.Time `json:"startedAt"`
	Transcript string    `json:"transcript"`
	Audio      string    `json:"audio"` // path to wav/mp3/m4a/raw
}
