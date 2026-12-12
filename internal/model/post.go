package model

import (
	"strconv"
	"strings"
	"time"
)

type Post struct {
	ID           int       `json:"id" xml:"id" yaml:"id"`
	UserID       int       `json:"userId" xml:"userId" yaml:"userId"`
	Content      string    `json:"content" xml:"content" yaml:"content"`
	ImageURL     string    `json:"imageUrl" xml:"imageUrl" yaml:"imageUrl"`
	Tags         []string  `json:"tags" xml:"tags>tag" yaml:"tags"`
	LikeCount    int       `json:"likeCount" xml:"likeCount" yaml:"likeCount"`
	CommentCount int       `json:"commentCount" xml:"commentCount" yaml:"commentCount"`
	CreatedAt    time.Time `json:"createdAt" xml:"createdAt" yaml:"createdAt"`
}

func (p Post) CSVHeader() []string {
	return []string{"id", "userId", "content", "imageUrl", "tags", "likeCount", "commentCount", "createdAt"}
}

func (p Post) CSVRow() []string {
	return []string{
		strconv.Itoa(p.ID),
		strconv.Itoa(p.UserID),
		p.Content,
		p.ImageURL,
		strings.Join(p.Tags, ";"),
		strconv.Itoa(p.LikeCount),
		strconv.Itoa(p.CommentCount),
		p.CreatedAt.Format(time.RFC3339),
	}
}

// FieldValues lets a tags filter match any one of the post's tags.
func (p Post) FieldValues(field string) ([]string, bool) {
	if field == "tags" {
		return p.Tags, true
	}
	return nil, false
}
