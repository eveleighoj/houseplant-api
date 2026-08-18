package tides

// ukhoTideEvent is the raw response shape from the UKHO API.
type ukhoTideEvent struct {
	EventType string  `json:"EventType"`
	DateTime  string  `json:"DateTime"`
	Height    float64 `json:"Height"`
}

// Event is a single entry in a tide window, ordered chronologically.
// Height is omitted for non-tide events such as WindsurfStart and WindsurfEnd.
type Event struct {
	Type     string   `json:"type"`
	DateTime string   `json:"dateTime"`
	Height   *float64 `json:"height,omitempty"`
}

// TideWindow is a high tide and its surrounding context, ordered by time.
// Acceptable is true if the window contains at least 90 minutes of daylight
// (30 minute rigging buffer + 60 minutes of surfing).
type TideWindow struct {
	Acceptable bool    `json:"acceptable"`
	Events     []Event `json:"events"`
}

// TideDay contains all tide windows for a given day along with daylight hours.
type TideDay struct {
	Date    string       `json:"date"`
	Sunrise string       `json:"sunrise"`
	Sunset  string       `json:"sunset"`
	Windows []TideWindow `json:"windows"`
}
