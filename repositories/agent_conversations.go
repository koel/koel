package repositories

import (
	"context"
	"slices"

	"go.laravel.com/model"

	"app/models"
)

func GetAgentConversationOfUser(ctx context.Context, user models.User, id string) (models.AgentConversation, error) {
	return orModelNotFound(model.Query[models.AgentConversation]().WhereEq("user_id", user.ID).Find(ctx, id))
}

// GetLatestMessagesInAgentConversation gives the oldest of them first.
func GetLatestMessagesInAgentConversation(ctx context.Context, conversation models.AgentConversation, limit int) ([]models.AgentConversationMessage, error) {
	messages, err := model.Query[models.AgentConversationMessage]().
		WhereEq("conversation_id", conversation.ID).
		OrderByDesc("id").
		Limit(limit).
		Get(ctx)
	slices.Reverse(messages)

	return messages, err
}
