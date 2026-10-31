// Package model defines the social media entities returned by the API.
package model

import (
	"strconv"
	"time"
)

type User struct {
	ID        int       `json:"id" xml:"id" yaml:"id"`
	Username  string    `json:"username" xml:"username" yaml:"username"`
	Name      string    `json:"name" xml:"name" yaml:"name"`
	Email     string    `json:"email" xml:"email" yaml:"email"`
	Bio       string    `json:"bio" xml:"bio" yaml:"bio"`
	AvatarURL string    `json:"avatarUrl" xml:"avatarUrl" yaml:"avatarUrl"`
	Verified  bool      `json:"verified" xml:"verified" yaml:"verified"`
	Followers int       `json:"followers" xml:"followers" yaml:"followers"`
	CreatedAt time.Time `json:"createdAt" xml:"createdAt" yaml:"createdAt"`
}

func (u User) CSVHeader() []string {
	return []string{"id", "username", "name", "email", "bio", "avatarUrl", "verified", "followers", "createdAt"}
}

func (u User) CSVRow() []string {
	return []string{
		strconv.Itoa(u.ID),
		u.Username,
		u.Name,
		u.Email,
		u.Bio,
		u.AvatarURL,
		strconv.FormatBool(u.Verified),
		strconv.Itoa(u.Followers),
		u.CreatedAt.Format(time.RFC3339),
	}
}
