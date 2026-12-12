package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/nikolamirilo/mock-api/internal/store"
)

func TestListPagination(t *testing.T) {
	srv := New(store.New(), nil)

	tests := []struct {
		path  string
		ids   []int
		total string
		link  string
	}{
		{"/api/json/posts", []int{1, 2, 3, 4, 5, 6, 7, 8}, "8", ""},
		{"/api/json/posts?limit=3", []int{1, 2, 3}, "8",
			`<http://example.com/api/json/posts?limit=3&page=1>; rel="first", ` +
				`<http://example.com/api/json/posts?limit=3&page=2>; rel="next", ` +
				`<http://example.com/api/json/posts?limit=3&page=3>; rel="last"`},
		{"/api/json/posts?page=2&limit=3", []int{4, 5, 6}, "8",
			`<http://example.com/api/json/posts?limit=3&page=1>; rel="first", ` +
				`<http://example.com/api/json/posts?limit=3&page=1>; rel="prev", ` +
				`<http://example.com/api/json/posts?limit=3&page=3>; rel="next", ` +
				`<http://example.com/api/json/posts?limit=3&page=3>; rel="last"`},
		{"/api/json/posts?page=3&limit=3", []int{7, 8}, "8",
			`<http://example.com/api/json/posts?limit=3&page=1>; rel="first", ` +
				`<http://example.com/api/json/posts?limit=3&page=2>; rel="prev", ` +
				`<http://example.com/api/json/posts?limit=3&page=3>; rel="last"`},
		{"/api/json/posts?page=9&limit=3", []int{}, "8", ""},
		{"/api/json/posts?userId=1&limit=1", []int{1}, "2",
			`<http://example.com/api/json/posts?limit=1&page=1&userId=1>; rel="first", ` +
				`<http://example.com/api/json/posts?limit=1&page=2&userId=1>; rel="next", ` +
				`<http://example.com/api/json/posts?limit=1&page=2&userId=1>; rel="last"`},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			rec := serve(srv, http.MethodGet, tt.path)
			assertIDs(t, rec, tt.ids)
			if got := rec.Header().Get("X-Total-Count"); got != tt.total {
				t.Errorf("X-Total-Count = %q; want %q", got, tt.total)
			}
			if tt.link != "" && rec.Header().Get("Link") != tt.link {
				t.Errorf("Link =\n%s\nwant\n%s", rec.Header().Get("Link"), tt.link)
			}
		})
	}
}

func TestListCursor(t *testing.T) {
	srv := New(store.New(), nil)

	var got []int
	path := "/api/json/comments?cursor=&limit=4"
	for range 5 {
		rec := serve(srv, http.MethodGet, path)
		got = append(got, decodeIDs(t, rec)...)
		next := rec.Header().Get("X-Next-Cursor")
		if next == "" {
			if strings.Contains(rec.Header().Get("Link"), `rel="next"`) {
				t.Error("last page has a next link")
			}
			break
		}
		if !strings.Contains(rec.Header().Get("Link"), "cursor="+next) {
			t.Errorf("Link %q does not contain the next cursor", rec.Header().Get("Link"))
		}
		path = "/api/json/comments?limit=4&cursor=" + next
	}
	if want := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}; !slices.Equal(got, want) {
		t.Errorf("ids = %v; want %v", got, want)
	}
}

func TestListFilters(t *testing.T) {
	srv := New(store.New(), nil)

	tests := []struct {
		path string
		ids  []int
	}{
		{"/api/json/posts?userId=3", []int{3, 8}},
		{"/api/json/posts?userId=1&userId=3", []int{1, 3, 7, 8}},
		{"/api/json/posts?tags=photography", []int{1, 7}},
		{"/api/json/posts?userId=1&tags=gear", []int{7}},
		{"/api/json/messages?read=false", []int{3, 5, 6}},
		{"/api/json/messages?senderId=1&read=true", []int{1}},
		{"/api/json/users?id=99", []int{}},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			assertIDs(t, serve(srv, http.MethodGet, tt.path), tt.ids)
		})
	}
}

func TestListFiltersOtherFormats(t *testing.T) {
	srv := New(store.New(), nil)

	rec := serve(srv, http.MethodGet, "/api/xml/posts?userId=3&limit=1")
	if body := rec.Body.String(); strings.Count(body, "<post>") != 1 || !strings.Contains(body, "<id>3</id>") {
		t.Errorf("unexpected XML body:\n%s", body)
	}
	if got := rec.Header().Get("X-Total-Count"); got != "2" {
		t.Errorf("X-Total-Count = %q; want 2", got)
	}
}

func TestListErrors(t *testing.T) {
	srv := New(store.New(), nil)

	tests := []struct {
		path     string
		contains string
	}{
		{"/api/json/posts?limit=0", "limit must be an integer between 1 and 100"},
		{"/api/json/posts?limit=101", "limit must be an integer between 1 and 100"},
		{"/api/json/posts?page=abc", "page must be a positive integer"},
		{"/api/json/posts?page=1&cursor=x", "use either page or cursor, not both"},
		{"/api/json/posts?cursor=nope", "cursor is invalid"},
		{"/api/xml/posts?author=1", "<message>unknown filter &#34;author&#34;"},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			rec := serve(srv, http.MethodGet, tt.path)
			if rec.Code != http.StatusBadRequest {
				t.Errorf("status = %d; want %d", rec.Code, http.StatusBadRequest)
			}
			if !strings.Contains(rec.Body.String(), tt.contains) {
				t.Errorf("body %q does not contain %q", rec.Body.String(), tt.contains)
			}
		})
	}
}

func assertIDs(t *testing.T, rec *httptest.ResponseRecorder, want []int) {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d; want %d: %s", rec.Code, http.StatusOK, rec.Body)
	}
	if got := decodeIDs(t, rec); !slices.Equal(got, want) {
		t.Errorf("ids = %v; want %v", got, want)
	}
}

func decodeIDs(t *testing.T, rec *httptest.ResponseRecorder) []int {
	t.Helper()
	var items []struct {
		ID int `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &items); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	ids := make([]int, len(items))
	for i, item := range items {
		ids[i] = item.ID
	}
	return ids
}
