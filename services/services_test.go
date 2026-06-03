package services

import (
	"bytes"
	"io"
	"net/http"
	"testing"
)

// mockHTTPClient implements HTTPClient for testing.
type mockHTTPClient struct {
	resp *http.Response
	err  error
}

func (m *mockHTTPClient) Do(req *http.Request) (*http.Response, error) {
	return m.resp, m.err
}

func TestFetchForecastWithClient_Success(t *testing.T) {
	jsonBody := `{
		"latitude": -34.0,
		"longitude": -59.0,
		"generationtime_ms": 0.5,
		"utc_offset_seconds": -10800,
		"timezone": "America/Argentina/Buenos_Aires",
		"timezone_abbreviation": "ART",
		"elevation": 25.0,
		"hourly_units": {
			"time": "iso8601",
			"precipitation_probability": "%",
			"precipitation": "mm",
			"temperature_2m": "°C",
			"apparent_temperature": "°C",
			"cloud_cover": "%",
			"wind_speed_10m": "km/h",
			"uv_index": "",
			"is_day": ""
		},
		"hourly": {
			"time": ["2024-01-01T00:00", "2024-01-01T01:00"],
			"precipitation_probability": [0, 10],
			"precipitation": [0.0, 0.0],
			"temperature_2m": [20.0, 21.0],
			"apparent_temperature": [20.0, 21.0],
			"cloud_cover": [30, 40],
			"wind_speed_10m": [10.0, 12.0],
			"uv_index": [0.0, 0.0],
			"is_day": [0, 0]
		}
	}`

	mock := &mockHTTPClient{
		resp: &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(bytes.NewBufferString(jsonBody)),
			Header:     make(http.Header),
		},
	}

	forecast, err := FetchForecastWithClient(mock, "-34", "-59")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if forecast.Latitude != -34.0 {
		t.Errorf("expected latitude -34.0, got %f", forecast.Latitude)
	}
	if len(forecast.Hourly.Time) != 2 {
		t.Errorf("expected 2 hourly entries, got %d", len(forecast.Hourly.Time))
	}
}

func TestFetchForecastWithClient_BadStatus(t *testing.T) {
	mock := &mockHTTPClient{
		resp: &http.Response{
			StatusCode: http.StatusBadRequest,
			Body:       io.NopCloser(bytes.NewBufferString(`{"error": true}`)),
			Header:     make(http.Header),
		},
	}

	_, err := FetchForecastWithClient(mock, "-34", "-59")
	if err == nil {
		t.Fatal("expected error for bad status code, got nil")
	}
}

func TestFetchForecastWithClient_NetworkError(t *testing.T) {
	mock := &mockHTTPClient{
		err: io.EOF,
	}

	_, err := FetchForecastWithClient(mock, "-34", "-59")
	if err == nil {
		t.Fatal("expected error for network failure, got nil")
	}
}
