package analytics

import (
	"testing"

	"github.com/MrKzya/statistiks/internal/model"
)

func TestReactionStats(t *testing.T) {
	var stats ReactionStats

	stats.add([]model.Reaction{
		{Emoji: "😂", Count: 3},
		{Emoji: "🔥", Count: 2},
	})

	stats.add([]model.Reaction{
		{Emoji: "😂", Count: 1},
	})

	if stats.Count != 6 {
		t.Errorf("expected 6 reactions, got %d", stats.Count)
	}

	if stats.Messages != 2 {
		t.Error("incorrect message count")
	}

	if stats.Max != 5 {
		t.Error("incorrect maximum")
	}

	if stats.Frequency["😂"] != 4 {
		t.Error("incorrect reaction frequency")
	}
}

func TestEmptyReactions(t *testing.T) {
	var stats ReactionStats

	stats.add(nil)

	if stats.Count != 0 || stats.Messages != 0 {
		t.Error("unexpected reactions")
	}
}

func TestCustomReactions(t *testing.T) {
	var stats ReactionStats

	stats.add([]model.Reaction{
		{Type: "custom_emoji", Count: 5},
		{Type: "emoji", Emoji: "👍", Count: 2},
	})

	if stats.Count != 2 {
		t.Error("custom reactions without emoji should be ignored")
	}
}

func TestSentReactions(t *testing.T) {
	var stats Stats

	msg := model.Message{
		FromID: "user1",
		Reactions: []model.Reaction{
			{
				Emoji: "🔥",
				Count: 2,
				Recent: []model.RecentReaction{
					{FromID: "user2"},
					{FromID: "user3"},
				},
			},
		},
	}

	stats.addSentReactions(msg)

	if CountSentReactions(stats) != 2 {
		t.Error("incorrect sent reaction count")
	}

	user := stats.SentReactions["user2"]

	if user == nil {
		t.Fatal("missing user")
	}

	if user.Frequency["🔥"] != 1 {
		t.Error("incorrect reaction frequency")
	}

	if user.Recipients["user1"] != 1 {
		t.Error("incorrect recipient count")
	}
}

func TestMissingReactionAuthor(t *testing.T) {
	var stats Stats

	stats.addSentReactions(model.Message{
		Reactions: []model.Reaction{
			{Emoji: "😂", Count: 3},
		},
	})

	if CountSentReactions(stats) != 0 {
		t.Error("unexpected reaction author")
	}
}
