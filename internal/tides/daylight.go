package tides

type daylightPeriod struct {
	Sunrise string
	Sunset  string
}

// getDaylight returns the sunrise and sunset for a given date.
// Currently returns hardcoded defaults — replace with a real API call when needed.
func getDaylight(date string) daylightPeriod {
	return daylightPeriod{
		Sunrise: date + "T06:00:00",
		Sunset:  date + "T21:00:00",
	}
}
