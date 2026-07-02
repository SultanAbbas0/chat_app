package usecase

import "github.com/SultanAbbas0/chat-app/internal/domain"

type ConversationsUseCase struct {
	convoRepo domain.ConversationRepository
}

func NewConversationsUseCase(convoRepo domain.ConversationRepository) *ConversationsUseCase {
	return &ConversationsUseCase{convoRepo: convoRepo}
}

func (uc *ConversationsUseCase) GetPrivateConversationID(userID1, userID2 uint) (*domain.Conversation, error) {
	return uc.convoRepo.GetPrivateConversationID(userID1, userID2)
}

func (uc *ConversationsUseCase) ChangeConversationTitle(conversationID uint, newTitle string) error {
	return uc.convoRepo.ChangeConversationTitle(conversationID, newTitle)
}
