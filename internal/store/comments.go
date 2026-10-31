package store

import "github.com/nikolamirilo/mock-api/internal/model"

func seedComments() []model.Comment {
	return []model.Comment{
		{ID: 1, PostID: 1, UserID: 2, Body: "Stunning colours!", LikeCount: 4, CreatedAt: timestamp(2024, 3, 2, 19, 2)},
		{ID: 2, PostID: 1, UserID: 4, Body: "Where was this taken?", LikeCount: 1, CreatedAt: timestamp(2024, 3, 2, 19, 40)},
		{ID: 3, PostID: 1, UserID: 1, Body: "Santa Monica pier, about 30 minutes before sunset.", LikeCount: 6, CreatedAt: timestamp(2024, 3, 2, 20, 5)},
		{ID: 4, PostID: 2, UserID: 3, Body: "Bold move. Hope the rollback plan is ready.", LikeCount: 12, CreatedAt: timestamp(2024, 3, 8, 16, 45)},
		{ID: 5, PostID: 2, UserID: 5, Body: "Friday deploys build character.", LikeCount: 7, CreatedAt: timestamp(2024, 3, 8, 17, 3)},
		{ID: 6, PostID: 3, UserID: 2, Body: "Great talk, the section on pagination was really helpful.", LikeCount: 9, CreatedAt: timestamp(2024, 3, 11, 10, 20)},
		{ID: 7, PostID: 3, UserID: 6, Body: "Is there a recording available?", LikeCount: 2, CreatedAt: timestamp(2024, 3, 11, 13, 0)},
		{ID: 8, PostID: 4, UserID: 1, Body: "Adding this to my travel list.", LikeCount: 3, CreatedAt: timestamp(2024, 3, 15, 14, 12)},
		{ID: 9, PostID: 5, UserID: 4, Body: "Made this last night, it was delicious.", LikeCount: 15, CreatedAt: timestamp(2024, 3, 19, 8, 25)},
		{ID: 10, PostID: 5, UserID: 2, Body: "How much garlic is too much garlic? Asking for a friend.", LikeCount: 8, CreatedAt: timestamp(2024, 3, 19, 12, 50)},
	}
}
