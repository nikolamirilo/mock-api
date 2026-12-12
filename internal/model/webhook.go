package model

import (
	"strconv"
	"strings"
	"time"
)

// Webhook is a subscription: matching events are POSTed, signed, to URL.
type Webhook struct {
	ID        int       `json:"id" xml:"id" yaml:"id"`
	URL       string    `json:"url" xml:"url" yaml:"url"`
	Events    []string  `json:"events" xml:"events>event" yaml:"events"`
	Secret    string    `json:"secret" xml:"secret" yaml:"secret"`
	CreatedAt time.Time `json:"createdAt" xml:"createdAt" yaml:"createdAt"`
}

func (w Webhook) CSVHeader() []string {
	return []string{"id", "url", "events", "secret", "createdAt"}
}

func (w Webhook) CSVRow() []string {
	return []string{
		strconv.Itoa(w.ID),
		w.URL,
		strings.Join(w.Events, ";"),
		w.Secret,
		w.CreatedAt.Format(time.RFC3339),
	}
}

// Delivery records one attempt to send an event to a webhook.
type Delivery struct {
	ID         int       `json:"id" xml:"id" yaml:"id"`
	WebhookID  int       `json:"webhookId" xml:"webhookId" yaml:"webhookId"`
	EventID    string    `json:"eventId" xml:"eventId" yaml:"eventId"`
	Event      string    `json:"event" xml:"event" yaml:"event"`
	Attempt    int       `json:"attempt" xml:"attempt" yaml:"attempt"`
	StatusCode int       `json:"statusCode" xml:"statusCode" yaml:"statusCode"`
	Success    bool      `json:"success" xml:"success" yaml:"success"`
	Error      string    `json:"error,omitempty" xml:"error,omitempty" yaml:"error,omitempty"`
	DurationMS int64     `json:"durationMs" xml:"durationMs" yaml:"durationMs"`
	SentAt     time.Time `json:"sentAt" xml:"sentAt" yaml:"sentAt"`
}

func (d Delivery) CSVHeader() []string {
	return []string{"id", "webhookId", "eventId", "event", "attempt", "statusCode", "success", "error", "durationMs", "sentAt"}
}

func (d Delivery) CSVRow() []string {
	return []string{
		strconv.Itoa(d.ID),
		strconv.Itoa(d.WebhookID),
		d.EventID,
		d.Event,
		strconv.Itoa(d.Attempt),
		strconv.Itoa(d.StatusCode),
		strconv.FormatBool(d.Success),
		d.Error,
		strconv.FormatInt(d.DurationMS, 10),
		d.SentAt.Format(time.RFC3339),
	}
}
