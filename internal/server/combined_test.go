package server

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/nikolamirilo/mock-api/internal/store"
)

// Tests for how writes, auth, failure simulation and paging work together.

func postJSON(h http.Handler, path, body string) *httptest.ResponseRecorder {
	return send(h, http.MethodPost, path, "application/json", body)
}

func TestSimulatedWriteFailureStoresNothing(t *testing.T) {
	s := store.New()
	srv := New(s, nil)
	before := len(s.Posts.All())

	rec := postJSON(srv, "/api/json/posts?status=503", `{"userId": 1, "content": "hello"}`)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d; want 503", rec.Code)
	}
	if got := len(s.Posts.All()); got != before {
		t.Errorf("posts = %d; want %d (simulated failure must not write)", got, before)
	}
}

func TestCreatedRecordIsListedWithPaging(t *testing.T) {
	s := store.New()
	srv := New(s, nil)

	if rec := postJSON(srv, "/api/json/posts", `{"userId": 2, "content": "paged"}`); rec.Code != http.StatusCreated {
		t.Fatalf("create: status = %d; want 201", rec.Code)
	}
	want := len(s.Posts.All())
	rec := serve(srv, http.MethodGet, "/api/json/posts?limit=2&delay=1")
	if rec.Code != http.StatusOK {
		t.Fatalf("list: status = %d; want 200", rec.Code)
	}
	if got := rec.Header().Get("X-Total-Count"); got != strconv.Itoa(want) {
		t.Errorf("X-Total-Count = %q; want %d (delay must not count as a filter)", got, want)
	}
}
