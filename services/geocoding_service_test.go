package services

import (
	"bytes"
	"io"
	"net/http"
	"testing"
)

func TestSearchLocationsWithClient_Success(t *testing.T) {
	jsonBody := `{
		"results": [
			{
				"id": 3430863,
				"name": "Mar del Plata",
				"latitude": -38.00042,
				"longitude": -57.5562,
				"country": "Argentina",
				"admin1": "Buenos Aires"
			},
			{
				"id": 3430861,
				"name": "Mar del Tuyú",
				"latitude": -36.57863,
				"longitude": -56.68928,
				"country": "Argentina",
				"admin1": "Buenos Aires"
			}
		]
	}`

	mock := &mockHTTPClient{
		resp: &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(bytes.NewBufferString(jsonBody)),
			Header:     make(http.Header),
		},
	}

	locations, err := SearchLocationsWithClient(mock, "Mar del")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(locations) != 2 {
		t.Fatalf("expected 2 locations, got %d", len(locations))
	}
	if locations[0].Name != "Mar del Plata" {
		t.Errorf("expected first location 'Mar del Plata', got '%s'", locations[0].Name)
	}
	if locations[0].Admin1 != "Buenos Aires" {
		t.Errorf("expected admin1 'Buenos Aires', got '%s'", locations[0].Admin1)
	}
}

func TestSearchLocationsWithClient_EmptyResults(t *testing.T) {
	jsonBody := `{"generationtime_ms": 0.3}`

	mock := &mockHTTPClient{
		resp: &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(bytes.NewBufferString(jsonBody)),
			Header:     make(http.Header),
		},
	}

	locations, err := SearchLocationsWithClient(mock, "NonExistentPlaceXYZ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if locations == nil || len(locations) != 0 {
		t.Errorf("expected empty non-nil slice, got %v", locations)
	}
}

func TestSearchLocationsWithClient_BadStatus(t *testing.T) {
	mock := &mockHTTPClient{
		resp: &http.Response{
			StatusCode: http.StatusInternalServerError,
			Body:       io.NopCloser(bytes.NewBufferString(`{"error": true}`)),
			Header:     make(http.Header),
		},
	}

	_, err := SearchLocationsWithClient(mock, "Cordoba")
	if err == nil {
		t.Fatal("expected error for bad status code, got nil")
	}
}
