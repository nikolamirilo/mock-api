package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestParseSimulation(t *testing.T) {
	tests := []struct {
		query string
		want  Simulation
		err   string
	}{
		{"", Simulation{}, ""},
		{"delay=250", Simulation{Delay: 250 * time.Millisecond}, ""},
		{"delay=2s", Simulation{Delay: 2 * time.Second}, ""},
		{"delay=31s", Simulation{}, "delay must be between"},
		{"delay=-5", Simulation{}, "delay must be between"},
		{"delay=soon", Simulation{}, "delay must be milliseconds"},
		{"status=503", Simulation{Status: 503, FailRate: 1}, ""},
		{"status=429", Simulation{Status: 429, FailRate: 1, RetryAfter: DefaultRetryAfter}, ""},
		{"status=429&retry_after=60", Simulation{Status: 429, FailRate: 1, RetryAfter: 60}, ""},
		{"status=503&retry_after=10", Simulation{Status: 503, FailRate: 1, RetryAfter: 10}, ""},
		{"status=200", Simulation{}, "status must be"},
		{"status=abc", Simulation{}, "status must be"},
		{"fail_rate=0.25", Simulation{FailRate: 0.25}, ""},
		{"status=502&fail_rate=0.5", Simulation{Status: 502, FailRate: 0.5}, ""},
		{"fail_rate=1.5", Simulation{}, "fail_rate must be"},
		{"retry_after=-1&status=429", Simulation{}, "retry_after must be"},
	}
	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			got, err := ParseSimulation(httptest.NewRequest(http.MethodGet, "/x?"+tt.query, nil))
			if tt.err != "" {
				if err == nil || !strings.Contains(err.Error(), tt.err) {
					t.Fatalf("err = %v; want containing %q", err, tt.err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}
			if got != tt.want {
				t.Errorf("got %+v; want %+v", got, tt.want)
			}
		})
	}
}

func TestSimulateFailRate(t *testing.T) {
	ok := func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }
	mux := http.NewServeMux()
	var next float64
	mux.HandleFunc("GET /api/{format}/x", Simulate(ok, func() float64 { return next }))

	tests := []struct {
		roll   float64
		status int
	}{
		{0.10, http.StatusBadGateway}, // below the 0.3 rate: fails
		{0.29, http.StatusBadGateway},
		{0.30, http.StatusOK}, // at or above the rate: passes through
		{0.90, http.StatusOK},
	}
	for _, tt := range tests {
		next = tt.roll
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/json/x?status=502&fail_rate=0.3", nil))
		if rec.Code != tt.status {
			t.Errorf("roll %.2f: status = %d; want %d", tt.roll, rec.Code, tt.status)
		}
	}
}
