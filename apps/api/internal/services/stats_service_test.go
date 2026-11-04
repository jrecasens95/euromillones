package services

import (
	"testing"
	"time"

	"euromillones/internal/models"
)

func TestCurrentRulesDrawsStartsOnFirstTwelveStarDraw(t *testing.T) {
	draws := []models.Draw{
		{DrawDate: time.Date(2016, time.September, 30, 0, 0, 0, 0, time.UTC)},
		{DrawDate: time.Date(2016, time.September, 27, 0, 0, 0, 0, time.UTC)},
		{DrawDate: time.Date(2016, time.September, 23, 0, 0, 0, 0, time.UTC)},
	}

	filtered := currentRulesDraws(draws)
	if len(filtered) != 2 {
		t.Fatalf("got %d draws, want 2", len(filtered))
	}
	if !filtered[1].DrawDate.Equal(currentRulesStart) {
		t.Fatalf("cutoff draw was not included")
	}
}
