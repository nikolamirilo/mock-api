package handler

import (
	"fmt"
	"math/rand/v2"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Limits for the simulation query parameters.
const (
	MaxDelay          = 30 * time.Second
	DefaultRetryAfter = 5
	maxRetryAfter     = 86400
)

// Simulation describes the failure and latency behaviour requested through
// query parameters on an API call.
type Simulation struct {
	Delay      time.Duration // wait before responding
	Status     int           // status to fail with (0 = 500 when FailRate hits)
	FailRate   float64       // probability in [0, 1] of failing
	RetryAfter int           // seconds for the Retry-After header (0 = unset)
}

// Active reports whether the simulation changes the response at all.
func (s Simulation) Active() bool {
	return s.Delay > 0 || s.Status != 0 || s.FailRate > 0
}

// ParseSimulation reads delay, status, fail_rate and retry_after from the
// query string. It returns an error message suitable for a 400 response.
func ParseSimulation(r *http.Request) (Simulation, error) {
	var s Simulation
	q := r.URL.Query()

	if v := q.Get("delay"); v != "" {
		d, err := parseDelay(v)
		if err != nil {
			return s, err
		}
		s.Delay = d
	}

	if v := q.Get("status"); v != "" {
		code, err := strconv.Atoi(v)
		if err != nil || code < 400 || code > 599 {
			return s, fmt.Errorf("status must be an integer between 400 and 599")
		}
		s.Status = code
	}

	s.FailRate = 1
	if v := q.Get("fail_rate"); v != "" {
		rate, err := strconv.ParseFloat(v, 64)
		if err != nil || rate < 0 || rate > 1 {
			return s, fmt.Errorf("fail_rate must be a number between 0 and 1")
		}
		s.FailRate = rate
	} else if s.Status == 0 {
		s.FailRate = 0
	}

	if v := q.Get("retry_after"); v != "" {
		sec, err := strconv.Atoi(v)
		if err != nil || sec < 0 || sec > maxRetryAfter {
			return s, fmt.Errorf("retry_after must be an integer number of seconds between 0 and %d", maxRetryAfter)
		}
		s.RetryAfter = sec
	} else if s.Status == http.StatusTooManyRequests {
		s.RetryAfter = DefaultRetryAfter
	}

	return s, nil
}

// parseDelay accepts a Go duration ("250ms", "2s") or a bare number of
// milliseconds ("250").
func parseDelay(v string) (time.Duration, error) {
	var d time.Duration
	if ms, err := strconv.Atoi(v); err == nil {
		d = time.Duration(ms) * time.Millisecond
	} else if d, err = time.ParseDuration(v); err != nil {
		return 0, fmt.Errorf(`delay must be milliseconds ("500") or a duration ("500ms", "2s")`)
	}
	if d < 0 || d > MaxDelay {
		return 0, fmt.Errorf("delay must be between 0 and %s", MaxDelay)
	}
	return d, nil
}

// Simulate wraps an API handler with failure and latency simulation driven by
// the query parameters delay, status, fail_rate and retry_after. Simulated
// errors are rendered in the format requested in the path. The roll function
// returns a number in [0, 1); pass nil to use math/rand.
func Simulate(next http.HandlerFunc, roll func() float64) http.HandlerFunc {
	if roll == nil {
		roll = rand.Float64
	}
	return func(w http.ResponseWriter, r *http.Request) {
		f, ok := format(w, r)
		if !ok {
			return
		}
		s, err := ParseSimulation(r)
		if err != nil {
			writeError(w, f, http.StatusBadRequest, err.Error())
			return
		}
		if !s.Active() {
			next(w, r)
			return
		}

		if s.Delay > 0 {
			timer := time.NewTimer(s.Delay)
			select {
			case <-timer.C:
			case <-r.Context().Done():
				timer.Stop()
				return
			}
			w.Header().Set("X-Mock-Delay", s.Delay.String())
		}

		if s.FailRate > 0 && roll() < s.FailRate {
			status := s.Status
			if status == 0 {
				status = http.StatusInternalServerError
			}
			if s.RetryAfter > 0 {
				w.Header().Set("Retry-After", strconv.Itoa(s.RetryAfter))
			}
			w.Header().Set("X-Mock-Simulated", "true")
			msg := strings.ToLower(http.StatusText(status))
			if msg == "" {
				msg = "error"
			}
			writeError(w, f, status, "simulated "+msg)
			return
		}

		next(w, r)
	}
}
