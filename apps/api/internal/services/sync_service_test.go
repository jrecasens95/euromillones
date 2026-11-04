package services

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestFetchRangeUsesAPIKeyAndPagination(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-API-Key") != "secret" {
			t.Error("missing API key")
		}
		if r.URL.Query().Get("from") != "2026-10-01" || r.URL.Query().Get("to") != "2026-11-01" {
			t.Errorf("unexpected range: %s", r.URL.RawQuery)
		}
		page := r.URL.Query().Get("page")
		fmt.Fprintf(w, `{"data":[{"drawDate":"2026-10-0%s","status":"COMPLETED","combination":[1,2,3,4,5],"resultData":{"estrellas":[1,2]}}],"meta":{"hasNext":%t}}`, page, page == "1")
	}))
	defer server.Close()

	service := &SyncService{apiKey: "secret", baseURL: server.URL, client: server.Client()}
	draws, err := service.fetchRange(
		time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC),
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(draws) != 2 {
		t.Fatalf("got %d draws, want 2", len(draws))
	}
}

func TestSplitRemoteCombinationAcceptsEmbeddedStars(t *testing.T) {
	numbers, stars, err := splitRemoteCombination([]int{1, 2, 3, 4, 5, 6, 7}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(numbers) != 5 || len(stars) != 2 || stars[0] != 6 || stars[1] != 7 {
		t.Fatalf("unexpected split: numbers=%v stars=%v", numbers, stars)
	}
}

func TestFetchRangeSplitsRequestsAt365Days(t *testing.T) {
	ranges := []string{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ranges = append(ranges, r.URL.Query().Get("from")+":"+r.URL.Query().Get("to"))
		fmt.Fprint(w, `{"data":[],"meta":{"hasNext":false}}`)
	}))
	defer server.Close()

	service := &SyncService{apiKey: "secret", baseURL: server.URL, client: server.Client()}
	_, err := service.fetchRange(
		time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(ranges) != 2 || ranges[0] != "2025-01-01:2025-12-31" || ranges[1] != "2026-01-01:2026-01-01" {
		t.Fatalf("unexpected ranges: %v", ranges)
	}
}
