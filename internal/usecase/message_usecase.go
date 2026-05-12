package usecase

import (
	"github.com/SultanAbbas0/chat-app/internal/domain"
	"github.com/SultanAbbas0/chat-app/internal/infrastructure/database"
)

type MessageUseCase struct {
	messageRepo database.MessageRepository
}

func NewMessageUseCase(messageRepo database.MessageRepository) *MessageUseCase {
	return &MessageUseCase{messageRepo: messageRepo}
}

func (uc *MessageUseCase) CreateMessage(message *domain.Message) (*domain.Message, error) {
	return uc.messageRepo.CreateMessage(message)
}
func (uc *MessageUseCase) GetMessagesByConversationID(conversationID uint, limit int, cursorID *uint) ([]domain.Message, error) {
	return uc.messageRepo.GetMessagesByConversationID(conversationID, limit, cursorID)
}
