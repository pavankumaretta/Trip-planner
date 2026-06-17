package planner

import (
	"testing"

	"github.com/pavankumaretta/trip-planner/backend/internal/model"
)

func TestBuildCreatesRequestedDays(t *testing.T) {
	req := model.GenerateRequest{Destination: "Boston", Days: 2, Interests: []string{"history"}}
	places := []model.Place{{ID: "1", Name: "Museum"}, {ID: "2", Name: "Park"}}

	result := Build(req, places)

	if len(result.Plans) != 2 {
		t.Fatalf("expected 2 day plans, got %d", len(result.Plans))
	}
	if result.ID == "" {
		t.Fatal("expected generated id")
	}
	if len(result.Plans[0].Stops) != 4 {
		t.Fatalf("expected 4 stops, got %d", len(result.Plans[0].Stops))
	}
}
