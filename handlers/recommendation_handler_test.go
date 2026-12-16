package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/agustin-Sanchez9/quemepongo-backend/models"
	"github.com/gofiber/fiber/v2"
)

func setupTestApp() *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: CustomErrorHandler,
	})
	app.Get("/health", HealthCheck)
	app.Post("/recommendation", GetRecommendation)
	return app
}

const validBody = `{
	"time": "2026-12-16T15:00",
	"temperature": 31.0,
	"apparent_temperature": 32.0,
	"precipitation_probability": 0,
	"precipitation": 0,
	"wind_speed": 10.0,
	"cloud_cover": 10,
	"uv_index": 10.0,
	"is_day": 1
}`

func postRecommendation(t *testing.T, app *fiber.App, body string) *http.Response {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/recommendation", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	return resp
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

func TestGetRecommendation_Success(t *testing.T) {
	app := setupTestApp()

	resp := postRecommendation(t, app, validBody)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	var got models.Response
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if got.Sunscreen != 2 || got.Glasses != 1 || got.Hat != 1 || got.Tshirt != 0 ||
		got.Pants != 0 || got.Footwear != 0 || got.Hoodie != 0 || got.Jacket != 0 {
		t.Errorf("unexpected recommendation: %+v", got)
	}
	if got.WeatherSummary.Time != "2026-12-16T15:00" || got.WeatherSummary.ApparentTemperature != 32.0 {
		t.Errorf("weather summary not echoed back: %+v", got.WeatherSummary)
	}
}

func TestGetRecommendation_ValidationErrors(t *testing.T) {
	app := setupTestApp()

	tests := []struct {
		name string
		body string
	}{
		{"Invalid JSON", `{not json`},
		{"Empty body", ``},
		{"Missing time", strings.Replace(validBody, `"time": "2026-12-16T15:00",`, ``, 1)},
		{"Missing apparent_temperature", strings.Replace(validBody, `"apparent_temperature": 32.0,`, ``, 1)},
		{"Missing is_day", strings.Replace(validBody, `,
	"is_day": 1`, ``, 1)},
		{"Precipitation probability > 100", strings.Replace(validBody, `"precipitation_probability": 0`, `"precipitation_probability": 150`, 1)},
		{"Negative precipitation", strings.Replace(validBody, `"precipitation": 0,`, `"precipitation": -1,`, 1)},
		{"Cloud cover > 100", strings.Replace(validBody, `"cloud_cover": 10`, `"cloud_cover": 101`, 1)},
		{"is_day not 0 or 1", strings.Replace(validBody, `"is_day": 1`, `"is_day": 2`, 1)},
		{"Wrong type", strings.Replace(validBody, `"temperature": 31.0`, `"temperature": "hot"`, 1)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := postRecommendation(t, app, tt.body)
			if resp.StatusCode != http.StatusBadRequest {
				t.Errorf("expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
			}
		})
	}
}
