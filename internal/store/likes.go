package store

import "github.com/nikolamirilo/mock-api/internal/model"

func seedLikes() []model.Like {
	return []model.Like{
		{ID: 1, PostID: 1, UserID: 2, CreatedAt: timestamp(2024, 3, 2, 19, 1)},
		{ID: 2, PostID: 1, UserID: 3, CreatedAt: timestamp(2024, 3, 2, 21, 14)},
		{ID: 3, PostID: 1, UserID: 5, CreatedAt: timestamp(2024, 3, 3, 7, 48)},
		{ID: 4, PostID: 2, UserID: 3, CreatedAt: timestamp(2024, 3, 8, 16, 44)},
		{ID: 5, PostID: 3, UserID: 1, CreatedAt: timestamp(2024, 3, 11, 9, 32)},
		{ID: 6, PostID: 3, UserID: 2, CreatedAt: timestamp(2024, 3, 11, 10, 18)},
		{ID: 7, PostID: 5, UserID: 1, CreatedAt: timestamp(2024, 3, 18, 20, 3)},
		{ID: 8, PostID: 5, UserID: 4, CreatedAt: timestamp(2024, 3, 19, 8, 20)},
		{ID: 9, PostID: 5, UserID: 6, CreatedAt: timestamp(2024, 3, 19, 18, 37)},
		{ID: 10, PostID: 8, UserID: 2, CreatedAt: timestamp(2024, 3, 27, 12, 1)},
	}
}
