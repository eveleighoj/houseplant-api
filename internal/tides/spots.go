package tides

type spot struct {
	StationID   string
	HoursBefore int
	HoursAfter  int
}

var knownSpots = map[string]spot{
	"chalkwell":  {StationID: "0110", HoursBefore: 2, HoursAfter: 2},
	"uncle-toms": {StationID: "0110", HoursBefore: 2, HoursAfter: 4},
}
