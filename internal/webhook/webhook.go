// Package webhook delivers signed event callbacks to subscribed URLs.
package webhook

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/nikolamirilo/mock-api/internal/model"
)

// Headers sent with every delivery.
const (
	HeaderEventID   = "X-Webhook-Id"
	HeaderEvent     = "X-Webhook-Event"
	HeaderTimestamp = "X-Webhook-Timestamp"
	HeaderSignature = "X-Webhook-Signature"
)

const maxDeliveriesPerHook = 50

// Event is the JSON body POSTed to a webhook URL.
type Event struct {
	ID        string    `json:"id"`
	Type      string    `json:"type"`
	CreatedAt time.Time `json:"createdAt"`
	Data      any       `json:"data"`
}

type Options struct {
	// Retries is how many times a failed delivery is retried. Default 2 (3 attempts in total).
	Retries int
	// Backoff is the wait before the first retry; it doubles after each retry. Default 1s.
	Backoff time.Duration
	// Timeout for one delivery attempt. Default 5s.
	Timeout time.Duration
}

// Dispatcher sends events to every webhook whose event filter matches.
type Dispatcher struct {
	hooks   func() []model.Webhook
	client  *http.Client
	retries int
	backoff time.Duration

	wg sync.WaitGroup

	mu             sync.Mutex
	deliveries     map[int][]model.Delivery
	nextDeliveryID int
}

// New returns a dispatcher that reads the current subscriptions from hooks on each event.
func New(hooks func() []model.Webhook, opts Options) *Dispatcher {
	if opts.Retries < 0 {
		opts.Retries = 0
	} else if opts.Retries == 0 {
		opts.Retries = 2
	}
	if opts.Backoff <= 0 {
		opts.Backoff = time.Second
	}
	if opts.Timeout <= 0 {
		opts.Timeout = 5 * time.Second
	}
	return &Dispatcher{
		hooks:          hooks,
		client:         &http.Client{Timeout: opts.Timeout},
		retries:        opts.Retries,
		backoff:        opts.Backoff,
		deliveries:     make(map[int][]model.Delivery),
		nextDeliveryID: 1,
	}
}

// Publish sends the event to every matching webhook in the background.
func (d *Dispatcher) Publish(eventType string, data any) {
	for _, hook := range d.hooks() {
		if Matches(hook.Events, eventType) {
			d.Send(hook, eventType, data)
		}
	}
}

// Send delivers one event to one webhook in the background, ignoring its event filter.
func (d *Dispatcher) Send(hook model.Webhook, eventType string, data any) {
	event := Event{ID: "evt_" + randomHex(12), Type: eventType, CreatedAt: time.Now().UTC().Truncate(time.Millisecond), Data: data}
	body, err := json.Marshal(event)
	if err != nil {
		slog.Error("encode webhook event", "event", eventType, "err", err)
		return
	}
	d.wg.Add(1)
	go func() {
		defer d.wg.Done()
		d.deliver(hook, event, body)
	}()
}

// Wait blocks until every pending delivery, retries included, has finished.
func (d *Dispatcher) Wait() {
	d.wg.Wait()
}

// Deliveries returns the most recent delivery attempts for a webhook, newest first.
func (d *Dispatcher) Deliveries(webhookID int) []model.Delivery {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := make([]model.Delivery, len(d.deliveries[webhookID]))
	copy(out, d.deliveries[webhookID])
	return out
}

func (d *Dispatcher) deliver(hook model.Webhook, event Event, body []byte) {
	wait := d.backoff
	for attempt := 1; attempt <= d.retries+1; attempt++ {
		if d.attempt(hook, event, body, attempt) {
			return
		}
		if attempt <= d.retries {
			time.Sleep(wait)
			wait *= 2
		}
	}
	slog.Warn("webhook delivery failed", "webhook", hook.ID, "event", event.Type, "eventId", event.ID)
}

func (d *Dispatcher) attempt(hook model.Webhook, event Event, body []byte, attempt int) bool {
	start := time.Now()
	rec := model.Delivery{
		WebhookID: hook.ID,
		EventID:   event.ID,
		Event:     event.Type,
		Attempt:   attempt,
		SentAt:    start.UTC(),
	}

	req, err := http.NewRequest(http.MethodPost, hook.URL, bytes.NewReader(body))
	if err != nil {
		rec.Error = err.Error()
		d.record(rec)
		return false
	}
	ts := strconv.FormatInt(start.Unix(), 10)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "mock-api-webhooks/1.0")
	req.Header.Set(HeaderEventID, event.ID)
	req.Header.Set(HeaderEvent, event.Type)
	req.Header.Set(HeaderTimestamp, ts)
	req.Header.Set(HeaderSignature, Sign(hook.Secret, ts, body))

	resp, err := d.client.Do(req)
	rec.DurationMS = time.Since(start).Milliseconds()
	if err != nil {
		rec.Error = err.Error()
		d.record(rec)
		return false
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
	_ = resp.Body.Close()

	rec.StatusCode = resp.StatusCode
	rec.Success = resp.StatusCode >= 200 && resp.StatusCode < 300
	if !rec.Success {
		rec.Error = fmt.Sprintf("unexpected status %d", resp.StatusCode)
	}
	d.record(rec)
	return rec.Success
}

func (d *Dispatcher) record(rec model.Delivery) {
	d.mu.Lock()
	defer d.mu.Unlock()
	rec.ID = d.nextDeliveryID
	d.nextDeliveryID++
	list := append([]model.Delivery{rec}, d.deliveries[rec.WebhookID]...)
	if len(list) > maxDeliveriesPerHook {
		list = list[:maxDeliveriesPerHook]
	}
	d.deliveries[rec.WebhookID] = list
}

// Sign returns the X-Webhook-Signature value: "sha256=" followed by the hex HMAC-SHA256 of
// "<timestamp>.<body>" keyed with the webhook secret.
func Sign(secret, timestamp string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp))
	mac.Write([]byte("."))
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

// Verify reports whether signature is valid for the timestamp and body.
func Verify(secret, timestamp string, body []byte, signature string) bool {
	return hmac.Equal([]byte(Sign(secret, timestamp, body)), []byte(signature))
}

// Matches reports whether eventType passes the filter. An empty filter matches everything;
// "*" matches everything and "post.*" matches every post event.
func Matches(filter []string, eventType string) bool {
	if len(filter) == 0 {
		return true
	}
	for _, f := range filter {
		if f == "*" || f == eventType {
			return true
		}
		if prefix, ok := strings.CutSuffix(f, ".*"); ok && strings.HasPrefix(eventType, prefix+".") {
			return true
		}
	}
	return false
}

// NewSecret returns a random signing secret.
func NewSecret() string {
	return "whsec_" + randomHex(24)
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
