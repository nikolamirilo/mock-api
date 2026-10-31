package model

import (
	"strconv"
	"time"
)

type Comment struct {
	ID        int       `json:"id" xml:"id" yaml:"id"`
	PostID    int       `json:"postId" xml:"postId" yaml:"postId"`
	UserID    int       `json:"userId" xml:"userId" yaml:"userId"`
	Body      string    `json:"body" xml:"body" yaml:"body"`
	LikeCount int       `json:"likeCount" xml:"likeCount" yaml:"likeCount"`
	CreatedAt time.Time `json:"createdAt" xml:"createdAt" yaml:"createdAt"`
}

func (c Comment) CSVHeader() []string {
	return []string{"id", "postId", "userId", "body", "likeCount", "createdAt"}
}

func (c Comment) CSVRow() []string {
	return []string{
		strconv.Itoa(c.ID),
		strconv.Itoa(c.PostID),
		strconv.Itoa(c.UserID),
		c.Body,
		strconv.Itoa(c.LikeCount),
		c.CreatedAt.Format(time.RFC3339),
	}
}
