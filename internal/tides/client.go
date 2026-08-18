package tides

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"
)

const ukhoBaseURL = "https://admiraltyapi.azure-api.net/uktidalapi/api/V1"

type Client struct {
	apiKey     string
	httpClient *http.Client
}

func NewClient(apiKey string) *Client {
	return &Client{
		apiKey:     apiKey,
		httpClient: &http.Client{},
	}
}

func (c *Client) GetWeekTides(stationID string, hoursBefore, hoursAfter int) ([]TideDay, error) {
	url := fmt.Sprintf("%s/stations/%s/TidalEvents?duration=7", ukhoBaseURL, stationID)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Ocp-Apim-Subscription-Key", c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calling UKHO API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("UKHO API returned status %d", resp.StatusCode)
	}

	var raw []ukhoTideEvent
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	return buildTideWindows(raw, hoursBefore, hoursAfter)
}

func buildTideWindows(events []ukhoTideEvent, hoursBefore, hoursAfter int) ([]TideDay, error) {
	dayMap := make(map[string]*TideDay)
	daylightCache := make(map[string][2]time.Time)
	var dates []string

	for i, e := range events {
		if e.EventType != "HighWater" {
			continue
		}

		date := strings.Split(e.DateTime, "T")[0]

		highTime, err := time.Parse("2006-01-02T15:04:05", e.DateTime)
		if err != nil {
			return nil, fmt.Errorf("parsing datetime %s: %w", e.DateTime, err)
		}

		windsurfStart := highTime.Add(-time.Duration(hoursBefore) * time.Hour)
		windsurfEnd := highTime.Add(time.Duration(hoursAfter) * time.Hour)

		if _, exists := dayMap[date]; !exists {
			dl := getDaylight(date)
			sunrise, err := time.Parse("2006-01-02T15:04:05", dl.Sunrise)
			if err != nil {
				return nil, fmt.Errorf("parsing sunrise for %s: %w", date, err)
			}
			sunset, err := time.Parse("2006-01-02T15:04:05", dl.Sunset)
			if err != nil {
				return nil, fmt.Errorf("parsing sunset for %s: %w", date, err)
			}
			daylightCache[date] = [2]time.Time{sunrise, sunset}
			dayMap[date] = &TideDay{Date: date, Sunrise: dl.Sunrise, Sunset: dl.Sunset}
			dates = append(dates, date)
		}

		sunrise := daylightCache[date][0]
		sunset := daylightCache[date][1]

		overlapStart := windsurfStart
		if sunrise.After(overlapStart) {
			overlapStart = sunrise
		}
		overlapEnd := windsurfEnd
		if sunset.Before(overlapEnd) {
			overlapEnd = sunset
		}
		acceptable := overlapEnd.Sub(overlapStart) >= 90*time.Minute

		var windowEvents []Event

		if i > 0 && events[i-1].EventType == "LowWater" {
			h := events[i-1].Height
			windowEvents = append(windowEvents, Event{
				Type:     events[i-1].EventType,
				DateTime: events[i-1].DateTime,
				Height:   &h,
			})
		}

		windowEvents = append(windowEvents, Event{
			Type:     "WindsurfStart",
			DateTime: windsurfStart.Format("2006-01-02T15:04:05"),
		})

		h := e.Height
		windowEvents = append(windowEvents, Event{
			Type:     e.EventType,
			DateTime: e.DateTime,
			Height:   &h,
		})

		windowEvents = append(windowEvents, Event{
			Type:     "WindsurfEnd",
			DateTime: windsurfEnd.Format("2006-01-02T15:04:05"),
		})

		if i < len(events)-1 && events[i+1].EventType == "LowWater" {
			h := events[i+1].Height
			windowEvents = append(windowEvents, Event{
				Type:     events[i+1].EventType,
				DateTime: events[i+1].DateTime,
				Height:   &h,
			})
		}

		dayMap[date].Windows = append(dayMap[date].Windows, TideWindow{
			Acceptable: acceptable,
			Events:     windowEvents,
		})
	}

	sort.Strings(dates)

	days := make([]TideDay, len(dates))
	for i, date := range dates {
		days[i] = *dayMap[date]
	}

	return days, nil
}
