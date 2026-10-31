package store

import "github.com/nikolamirilo/mock-api/internal/model"

func seedMessages() []model.Message {
	return []model.Message{
		{ID: 1, SenderID: 1, RecipientID: 2, Body: "Hey Bob, are you coming to the meetup on Thursday?", Read: true, SentAt: timestamp(2024, 3, 10, 10, 0)},
		{ID: 2, SenderID: 2, RecipientID: 1, Body: "Yes! I'll be there around 7.", Read: true, SentAt: timestamp(2024, 3, 10, 10, 5)},
		{ID: 3, SenderID: 3, RecipientID: 5, Body: "Loved your pasta recipe. Would you join our community cookbook?", Read: false, SentAt: timestamp(2024, 3, 19, 9, 40)},
		{ID: 4, SenderID: 4, RecipientID: 1, Body: "Can I use your pier photo on my travel blog? I'll credit you.", Read: true, SentAt: timestamp(2024, 3, 20, 17, 25)},
		{ID: 5, SenderID: 1, RecipientID: 4, Body: "Of course, go ahead!", Read: false, SentAt: timestamp(2024, 3, 20, 18, 2)},
		{ID: 6, SenderID: 6, RecipientID: 3, Body: "Thanks for the API docs tips, they really helped.", Read: false, SentAt: timestamp(2024, 3, 28, 21, 15)},
	}
}
