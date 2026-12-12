package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nikolamirilo/mock-api/internal/store"
	"github.com/nikolamirilo/mock-api/internal/webhook"
)

func TestWrites(t *testing.T) {
	tests := []struct {
		name        string
		method      string
		path        string
		contentType string
		body        string
		status      int
		contains    string
	}{
		{"create post", "POST", "/api/json/posts", "application/json", `{"userId":1,"content":"hi"}`, 201, `"id": 9`},
		{"create without content type", "POST", "/api/json/posts", "", `{"userId":1,"content":"hi"}`, 201, `"content": "hi"`},
		{"create from xml", "POST", "/api/json/posts", "application/xml", `<post><userId>2</userId><content>from xml</content><tags><tag>a</tag></tags></post>`, 201, `"from xml"`},
		{"create from yaml", "POST", "/api/xml/comments", "application/yaml", "postId: 1\nuserId: 2\nbody: from yaml\n", 201, "<body>from yaml</body>"},
		{"create with free id", "POST", "/api/json/users", "application/json", `{"id":50,"username":"new_user","name":"New","email":"new@example.com"}`, 201, `"id": 50`},
		{"create with taken id", "POST", "/api/json/users", "application/json", `{"id":1,"username":"new_user","name":"New","email":"new@example.com"}`, 409, "id 1 already exists"},
		{"duplicate username", "POST", "/api/json/users", "application/json", `{"username":"ALICE_J","name":"A","email":"a2@example.com"}`, 409, `username \"ALICE_J\" is already taken`},
		{"duplicate like", "POST", "/api/yaml/likes", "application/json", `{"postId":1,"userId":2}`, 409, "already likes post 1"},
		{"missing fields", "POST", "/api/json/users", "application/json", `{}`, 422, "username is required; name is required; email is required"},
		{"unknown reference", "POST", "/api/json/posts", "application/json", `{"userId":99,"content":"x"}`, 422, "user 99 does not exist"},
		{"message to self", "POST", "/api/json/messages", "application/json", `{"senderId":1,"recipientId":1,"body":"x"}`, 422, "must be different users"},
		{"malformed json", "POST", "/api/json/posts", "application/json", `{"userId":`, 400, "invalid request body"},
		{"wrong field type", "POST", "/api/json/posts", "application/json", `{"userId":"one"}`, 400, "invalid request body"},
		{"empty body", "POST", "/api/json/posts", "application/json", ``, 400, "request body is required"},
		{"unsupported content type", "POST", "/api/json/posts", "text/plain", `hi`, 415, "unsupported Content-Type"},
		{"error in csv", "POST", "/api/csv/posts", "application/json", `{}`, 422, "422,validation failed"},
		{"replace", "PUT", "/api/json/posts/2", "application/json", `{"userId":2,"content":"edited"}`, 200, `"createdAt": "2024-03-08T16:20:00Z"`},
		{"replace missing", "PUT", "/api/json/posts/99", "application/json", `{"userId":2,"content":"x"}`, 404, "post 99 not found"},
		{"replace id mismatch", "PUT", "/api/json/posts/2", "application/json", `{"id":3,"userId":2,"content":"x"}`, 422, "does not match id in path"},
		{"replace into conflict", "PUT", "/api/json/users/2", "application/json", `{"username":"alice_j","name":"B","email":"bob@example.com"}`, 409, "already taken"},
		{"replace keeping own username", "PUT", "/api/json/users/2", "application/json", `{"username":"bob.smith","name":"Bobby","email":"bob@example.com"}`, 200, `"Bobby"`},
		{"replace bad id", "PUT", "/api/json/posts/x", "application/json", `{}`, 400, "id must be an integer"},
		{"delete", "DELETE", "/api/json/comments/1", "", "", 204, ""},
		{"delete missing", "DELETE", "/api/xml/comments/99", "", "", 404, "<message>comment 99 not found</message>"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := New(store.New(), nil)
			rec := send(srv, tt.method, tt.path, tt.contentType, tt.body)
			if rec.Code != tt.status {
				t.Errorf("status = %d; want %d (body %s)", rec.Code, tt.status, rec.Body)
			}
			if !strings.Contains(rec.Body.String(), tt.contains) {
				t.Errorf("body %q does not contain %q", rec.Body.String(), tt.contains)
			}
		})
	}
}

func TestCreateThenReadAndDelete(t *testing.T) {
	srv := New(store.New(), nil)

	rec := send(srv, "POST", "/api/xml/posts", "application/json", `{"userId":1,"content":"new"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status = %d", rec.Code)
	}
	loc := rec.Header().Get("Location")
	if loc != "/api/xml/posts/9" {
		t.Fatalf("Location = %q; want /api/xml/posts/9", loc)
	}
	if rec := send(srv, "GET", loc, "", ""); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "<content>new</content>") {
		t.Fatalf("GET %s = %d %s", loc, rec.Code, rec.Body)
	}
	if rec := send(srv, "DELETE", loc, "", ""); rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
		t.Fatalf("DELETE = %d %q", rec.Code, rec.Body)
	}
	if rec := send(srv, "GET", loc, "", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("GET after delete = %d", rec.Code)
	}
}

type received struct {
	headers http.Header
	body    []byte
}

type receiver struct {
	mu       sync.Mutex
	got      []received
	failures int // respond 500 this many times first
}

func (rc *receiver) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	rc.mu.Lock()
	defer rc.mu.Unlock()
	rc.got = append(rc.got, received{r.Header.Clone(), body})
	if rc.failures > 0 {
		rc.failures--
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func TestWebhooks(t *testing.T) {
	rc := &receiver{}
	target := httptest.NewServer(rc)
	defer target.Close()

	s := store.New()
	hooks := webhook.New(s.Webhooks.All, webhook.Options{Backoff: time.Millisecond})
	srv := New(s, hooks)

	rec := send(srv, "POST", "/api/json/webhooks", "application/json",
		`{"url":"`+target.URL+`","events":["post.*"],"secret":"s3cret"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create webhook = %d %s", rec.Code, rec.Body)
	}

	send(srv, "POST", "/api/json/comments", "application/json", `{"postId":1,"userId":1,"body":"not a post event"}`)
	send(srv, "POST", "/api/json/posts", "application/json", `{"userId":1,"content":"hello"}`)
	send(srv, "DELETE", "/api/json/posts/1", "", "")
	hooks.Wait()

	if len(rc.got) != 2 {
		t.Fatalf("received %d deliveries; want 2", len(rc.got))
	}
	// Deliveries run concurrently, so they can arrive in any order.
	slices.SortFunc(rc.got, func(a, b received) int {
		return strings.Compare(a.headers.Get(webhook.HeaderEvent), b.headers.Get(webhook.HeaderEvent))
	})
	for i, want := range []string{"post.created", "post.deleted"} {
		got := rc.got[i]
		if e := got.headers.Get(webhook.HeaderEvent); e != want {
			t.Errorf("delivery %d event = %q; want %q", i, e, want)
		}
		ts := got.headers.Get(webhook.HeaderTimestamp)
		if !webhook.Verify("s3cret", ts, got.body, got.headers.Get(webhook.HeaderSignature)) {
			t.Errorf("delivery %d: signature does not verify", i)
		}
		var event webhook.Event
		if err := json.Unmarshal(got.body, &event); err != nil {
			t.Fatal(err)
		}
		if event.Type != want || event.ID != got.headers.Get(webhook.HeaderEventID) || event.Data == nil {
			t.Errorf("delivery %d body = %s", i, got.body)
		}
	}
	if !strings.Contains(string(rc.got[0].body), `"content":"hello"`) {
		t.Errorf("created event body = %s", rc.got[0].body)
	}
}

func TestWebhookRetriesAndDeliveries(t *testing.T) {
	rc := &receiver{failures: 1}
	target := httptest.NewServer(rc)
	defer target.Close()

	s := store.New()
	hooks := webhook.New(s.Webhooks.All, webhook.Options{Backoff: time.Millisecond})
	srv := New(s, hooks)

	rec := send(srv, "POST", "/api/json/webhooks", "application/json", `{"url":"`+target.URL+`"}`)
	var hook struct {
		ID     int    `json:"id"`
		Secret string `json:"secret"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &hook)
	if !strings.HasPrefix(hook.Secret, "whsec_") {
		t.Fatalf("generated secret = %q", hook.Secret)
	}

	if rec := send(srv, "POST", "/api/json/webhooks/1/ping", "", ""); rec.Code != http.StatusAccepted {
		t.Fatalf("ping = %d", rec.Code)
	}
	hooks.Wait()

	rec = send(srv, "GET", "/api/json/webhooks/1/deliveries", "", "")
	var deliveries []struct {
		Attempt    int    `json:"attempt"`
		StatusCode int    `json:"statusCode"`
		Success    bool   `json:"success"`
		Event      string `json:"event"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &deliveries); err != nil {
		t.Fatalf("decode deliveries: %v (%s)", err, rec.Body)
	}
	if len(deliveries) != 2 ||
		deliveries[0].Attempt != 2 || !deliveries[0].Success ||
		deliveries[1].Attempt != 1 || deliveries[1].StatusCode != 500 || deliveries[1].Event != "ping" {
		t.Errorf("deliveries = %+v", deliveries)
	}
}

func TestWebhookValidation(t *testing.T) {
	srv := New(store.New(), nil)
	rec := send(srv, "POST", "/api/json/webhooks", "application/json", `{"url":"ftp://x","events":["post.exploded"]}`)
	if rec.Code != http.StatusUnprocessableEntity ||
		!strings.Contains(rec.Body.String(), "absolute http or https URL") ||
		!strings.Contains(rec.Body.String(), `unknown event \"post.exploded\"`) {
		t.Errorf("got %d %s", rec.Code, rec.Body)
	}
	if rec := send(srv, "POST", "/api/json/webhooks/9/ping", "", ""); rec.Code != http.StatusNotFound {
		t.Errorf("ping missing webhook = %d; want 404", rec.Code)
	}
}

func send(h http.Handler, method, path, contentType, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestSecureWrites(t *testing.T) {
	srv := New(store.New(), nil)
	body := `{"userId":1,"content":"secure"}`

	if rec := send(srv, "POST", "/secure/api/json/posts", "application/json", body); rec.Code != http.StatusUnauthorized {
		t.Errorf("without credentials = %d; want 401", rec.Code)
	}
	req := httptest.NewRequest("POST", "/secure/api/json/posts", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer mock-valid-token")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Errorf("with credentials = %d; want 201 (%s)", rec.Code, rec.Body)
	}
	if rec := send(srv, "GET", "/api/json/posts?content=secure", "", ""); !strings.Contains(rec.Body.String(), `"secure"`) {
		t.Errorf("created post not listed by filter: %s", rec.Body)
	}
}
