package model

import (
	"strconv"
	"time"
)

type Like struct {
	ID        int       `json:"id" xml:"id" yaml:"id"`
	PostID    int       `json:"postId" xml:"postId" yaml:"postId"`
	UserID    int       `json:"userId" xml:"userId" yaml:"userId"`
	CreatedAt time.Time `json:"createdAt" xml:"createdAt" yaml:"createdAt"`
}

func (l Like) CSVHeader() []string {
	return []string{"id", "postId", "userId", "createdAt"}
}

func (l Like) CSVRow() []string {
	return []string{
		strconv.Itoa(l.ID),
		strconv.Itoa(l.PostID),
		strconv.Itoa(l.UserID),
		l.CreatedAt.Format(time.RFC3339),
	}
}
