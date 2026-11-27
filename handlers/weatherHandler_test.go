package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func setupTestApp() *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: CustomErrorHandler,
	})
	app.Get("/health", HealthCheck)
	app.Get("/forecast", GetForecast)
	app.Get("/locations", GetLocations)
	app.Get("/locations/reverse", GetReverseLocation)
	return app
}

func TestHealthCheck(t *testing.T) {
	app := setupTestApp()

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}
}

func TestGetForecast_ValidationErrors(t *testing.T) {
	app := setupTestApp()

	tests := []struct {
		name           string
		url            string
		expectedStatus int
	}{
		{
			name:           "Missing latitude or longitude",
			url:            "/forecast?latitude=-34",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Invalid latitude out of range",
			url:            "/forecast?latitude=-95&longitude=-59&day=0&hour=12",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Invalid longitude out of range",
			url:            "/forecast?latitude=-34&longitude=200&day=0&hour=12",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Non-numeric day",
			url:            "/forecast?latitude=-34&longitude=-59&day=abc&hour=12",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Day out of range (negative)",
			url:            "/forecast?latitude=-34&longitude=-59&day=-1&hour=12",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Day out of range (> 6)",
			url:            "/forecast?latitude=-34&longitude=-59&day=7&hour=12",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Hour out of range (> 23)",
			url:            "/forecast?latitude=-34&longitude=-59&day=0&hour=24",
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
