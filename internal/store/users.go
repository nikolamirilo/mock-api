package store

import "github.com/nikolamirilo/mock-api/internal/model"

func seedUsers() []model.User {
	return []model.User{
		{
			ID:        1,
			Username:  "alice_j",
			Name:      "Alice Johnson",
			Email:     "alice@example.com",
			Bio:       "Photographer and coffee enthusiast.",
			AvatarURL: "https://example.com/avatars/1.png",
			Verified:  true,
			Followers: 1520,
			CreatedAt: timestamp(2023, 1, 12, 8, 15),
		},
		{
			ID:        2,
			Username:  "bob.smith",
			Name:      "Bob Smith",
			Email:     "bob@example.com",
			Bio:       "Software engineer. Building things for the web.",
			AvatarURL: "https://example.com/avatars/2.png",
			Verified:  false,
			Followers: 342,
			CreatedAt: timestamp(2023, 2, 3, 14, 40),
		},
		{
			ID:        3,
			Username:  "carla_dev",
			Name:      "Carla Mendes",
			Email:     "carla@example.com",
			Bio:       "Open source maintainer & conference speaker.",
			AvatarURL: "https://example.com/avatars/3.png",
			Verified:  true,
			Followers: 8910,
			CreatedAt: timestamp(2023, 4, 21, 10, 5),
		},
		{
			ID:        4,
			Username:  "dan.travels",
			Name:      "Daniel Kim",
			Email:     "daniel@example.com",
			Bio:       "Exploring the world one city at a time.",
			AvatarURL: "https://example.com/avatars/4.png",
			Verified:  false,
			Followers: 2274,
			CreatedAt: timestamp(2023, 6, 9, 19, 30),
		},
		{
			ID:        5,
			Username:  "emma.cooks",
			Name:      "Emma Wilson",
			Email:     "emma@example.com",
			Bio:       "Home cook sharing simple recipes.",
			AvatarURL: "https://example.com/avatars/5.png",
			Verified:  true,
			Followers: 15403,
			CreatedAt: timestamp(2023, 8, 17, 7, 50),
		},
		{
			ID:        6,
			Username:  "felix_music",
			Name:      "Felix Novak",
			Email:     "felix@example.com",
			Bio:       "Guitarist. Vinyl collector.",
			AvatarURL: "https://example.com/avatars/6.png",
			Verified:  false,
			Followers: 87,
			CreatedAt: timestamp(2023, 11, 2, 22, 10),
		},
	}
}
