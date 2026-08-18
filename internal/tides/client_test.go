package tides

import (
	"testing"
)

func highWater(dateTime string, height float64) ukhoTideEvent {
	return ukhoTideEvent{EventType: "HighWater", DateTime: dateTime, Height: height}
}

func lowWater(dateTime string, height float64) ukhoTideEvent {
	return ukhoTideEvent{EventType: "LowWater", DateTime: dateTime, Height: height}
}

func TestBuildTideWindows_AcceptableWhenFullyInDaylight(t *testing.T) {
	events := []ukhoTideEvent{
		highWater("2026-06-01T12:00:00", 4.5),
	}

	days, err := buildTideWindows(events, 2, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(days) != 1 {
		t.Fatalf("expected 1 day, got %d", len(days))
	}
	if len(days[0].Windows) != 1 {
		t.Fatalf("expected 1 window, got %d", len(days[0].Windows))
	}
	if !days[0].Windows[0].Acceptable {
		t.Error("expected window fully within 06:00-21:00 daylight to be acceptable")
	}
}

func TestBuildTideWindows_NotAcceptableWhenBeforeSunrise(t *testing.T) {
	events := []ukhoTideEvent{
		highWater("2026-06-01T04:00:00", 4.5),
	}

	days, err := buildTideWindows(events, 1, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if days[0].Windows[0].Acceptable {
		t.Error("expected window entirely before sunrise (06:00) to be unacceptable")
	}
}

func TestBuildTideWindows_AcceptableAtExactly90MinuteBoundary(t *testing.T) {
	// windsurfStart 03:30, windsurfEnd 07:30; sunrise 06:00 -> overlap is exactly 90 minutes.
	events := []ukhoTideEvent{
		highWater("2026-06-01T04:30:00", 4.5),
	}

	days, err := buildTideWindows(events, 1, 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !days[0].Windows[0].Acceptable {
		t.Error("expected exactly 90 minutes of overlap to be acceptable (inclusive boundary)")
	}
}

func TestBuildTideWindows_NotAcceptableJustUnder90MinuteBoundary(t *testing.T) {
	// windsurfStart 03:29, windsurfEnd 07:29; sunrise 06:00 -> overlap is 89 minutes.
	events := []ukhoTideEvent{
		highWater("2026-06-01T04:29:00", 4.5),
	}

	days, err := buildTideWindows(events, 1, 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if days[0].Windows[0].Acceptable {
		t.Error("expected 89 minutes of overlap to be unacceptable")
	}
}

func TestBuildTideWindows_IncludesNeighboringLowWaterEvents(t *testing.T) {
	events := []ukhoTideEvent{
		lowWater("2026-06-01T09:00:00", 0.8),
		highWater("2026-06-01T12:00:00", 4.5),
		lowWater("2026-06-01T15:00:00", 0.9),
	}

	days, err := buildTideWindows(events, 1, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	window := days[0].Windows[0]
	wantTypes := []string{"LowWater", "WindsurfStart", "HighWater", "WindsurfEnd", "LowWater"}
	if len(window.Events) != len(wantTypes) {
		t.Fatalf("expected %d events, got %d: %+v", len(wantTypes), len(window.Events), window.Events)
	}
	for i, wantType := range wantTypes {
		if window.Events[i].Type != wantType {
			t.Errorf("event %d: expected type %s, got %s", i, wantType, window.Events[i].Type)
		}
	}
	if window.Events[0].DateTime != "2026-06-01T09:00:00" {
		t.Errorf("expected leading LowWater at 09:00, got %s", window.Events[0].DateTime)
	}
	if window.Events[len(window.Events)-1].DateTime != "2026-06-01T15:00:00" {
		t.Errorf("expected trailing LowWater at 15:00, got %s", window.Events[len(window.Events)-1].DateTime)
	}
}

func TestBuildTideWindows_NoNeighboringLowWaterWhenAbsent(t *testing.T) {
	events := []ukhoTideEvent{
		highWater("2026-06-01T12:00:00", 4.5),
	}

	days, err := buildTideWindows(events, 1, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	window := days[0].Windows[0]
	wantTypes := []string{"WindsurfStart", "HighWater", "WindsurfEnd"}
	if len(window.Events) != len(wantTypes) {
		t.Fatalf("expected %d events, got %d: %+v", len(wantTypes), len(window.Events), window.Events)
	}
	for i, wantType := range wantTypes {
		if window.Events[i].Type != wantType {
			t.Errorf("event %d: expected type %s, got %s", i, wantType, window.Events[i].Type)
		}
	}
}

func TestBuildTideWindows_GroupsByDayAndSortsDatesAscending(t *testing.T) {
	events := []ukhoTideEvent{
		highWater("2026-06-03T12:00:00", 4.5),
		highWater("2026-06-01T12:00:00", 4.4),
		highWater("2026-06-01T23:00:00", 4.6),
		highWater("2026-06-02T12:00:00", 4.3),
	}

	days, err := buildTideWindows(events, 1, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(days) != 3 {
		t.Fatalf("expected 3 days, got %d", len(days))
	}
	wantDates := []string{"2026-06-01", "2026-06-02", "2026-06-03"}
	for i, want := range wantDates {
		if days[i].Date != want {
			t.Errorf("day %d: expected date %s, got %s", i, want, days[i].Date)
		}
	}
	if len(days[0].Windows) != 2 {
		t.Fatalf("expected 2 windows on 2026-06-01, got %d", len(days[0].Windows))
	}
}

func TestBuildTideWindows_IgnoresLowWaterOnlyEvents(t *testing.T) {
	events := []ukhoTideEvent{
		lowWater("2026-06-01T06:00:00", 0.8),
		lowWater("2026-06-01T18:00:00", 0.9),
	}

	days, err := buildTideWindows(events, 1, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(days) != 0 {
		t.Fatalf("expected no days when there are no HighWater events, got %d", len(days))
	}
}

func TestBuildTideWindows_ErrorsOnMalformedDateTime(t *testing.T) {
	events := []ukhoTideEvent{
		highWater("not-a-datetime", 4.5),
	}

	_, err := buildTideWindows(events, 1, 1)
	if err == nil {
		t.Fatal("expected error for malformed DateTime, got nil")
	}
}
