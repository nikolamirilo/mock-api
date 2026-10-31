package model

import (
	"strconv"
	"time"
)

type Message struct {
	ID          int       `json:"id" xml:"id" yaml:"id"`
	SenderID    int       `json:"senderId" xml:"senderId" yaml:"senderId"`
	RecipientID int       `json:"recipientId" xml:"recipientId" yaml:"recipientId"`
	Body        string    `json:"body" xml:"body" yaml:"body"`
	Read        bool      `json:"read" xml:"read" yaml:"read"`
	SentAt      time.Time `json:"sentAt" xml:"sentAt" yaml:"sentAt"`
}

func (m Message) CSVHeader() []string {
	return []string{"id", "senderId", "recipientId", "body", "read", "sentAt"}
}

func (m Message) CSVRow() []string {
	return []string{
		strconv.Itoa(m.ID),
		strconv.Itoa(m.SenderID),
		strconv.Itoa(m.RecipientID),
		m.Body,
		strconv.FormatBool(m.Read),
		m.SentAt.Format(time.RFC3339),
	}
}
