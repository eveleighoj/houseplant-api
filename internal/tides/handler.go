package tides

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

type tidesInput struct {
	Spot string `path:"spot" doc:"Windsurfing spot name (e.g. chalkwell, uncle-toms)"`
}

type tidesOutput struct {
	Body struct {
		Spot string    `json:"spot"`
		Days []TideDay `json:"days"`
	}
}

func RegisterRoutes(api huma.API, apiKey string) {
	client := NewClient(apiKey)

	huma.Register(api, huma.Operation{
		OperationID: "get-week-tides",
		Method:      http.MethodGet,
		Path:        "/tides/{spot}",
		Summary:     "Get tide windows for the next 7 days for a windsurfing spot",
		Tags:        []string{"Tides"},
	}, func(ctx context.Context, input *tidesInput) (*tidesOutput, error) {
		s, ok := knownSpots[input.Spot]
		if !ok {
			return nil, huma.Error404NotFound("unknown spot: "+input.Spot, nil)
		}

		days, err := client.GetWeekTides(s.StationID, s.HoursBefore, s.HoursAfter)
		if err != nil {
			return nil, huma.Error502BadGateway("failed to fetch tides", err)
		}

		out := &tidesOutput{}
		out.Body.Spot = input.Spot
		out.Body.Days = days
		return out, nil
	})
}
