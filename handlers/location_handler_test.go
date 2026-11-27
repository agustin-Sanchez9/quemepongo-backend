package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetLocations_ValidationErrors(t *testing.T) {
	app := setupTestApp()

	tests := []struct {
		name           string
		url            string
		expectedStatus int
	}{
		{
			name:           "Missing query parameter q",
			url:            "/locations",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Empty query parameter q",
			url:            "/locations?q=",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Query parameter q too short (1 char)",
			url:            "/locations?q=a",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Query parameter q only spaces",
			url:            "/locations?q=%20%20",
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.url, nil)
			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if resp.StatusCode != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, resp.StatusCode)
			}
		})
	}
}

func TestGetReverseLocation_ValidationErrors(t *testing.T) {
	app := setupTestApp()

	tests := []struct {
		name           string
		url            string
		expectedStatus int
	}{
		{
			name:           "Missing latitude and longitude",
			url:            "/locations/reverse",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Missing longitude",
			url:            "/locations/reverse?latitude=-34.4587",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Invalid latitude",
			url:            "/locations/reverse?latitude=100&longitude=-58.914",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Invalid longitude",
			url:            "/locations/reverse?latitude=-34.4587&longitude=-200",
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.url, nil)
			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if resp.StatusCode != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, resp.StatusCode)
			}
		})
	}
}
