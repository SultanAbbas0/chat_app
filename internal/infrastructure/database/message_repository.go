package database

import (
	"github.com/SultanAbbas0/chat-app/internal/domain"
	"gorm.io/gorm"
)

type MessageRepository struct {
	db *gorm.DB
}

func NewMessageRepository(db *gorm.DB) *MessageRepository {
	return &MessageRepository{db: db}
}

func (r *MessageRepository) CreateMessage(message *domain.Message) (*domain.Message, error) {
	if err := r.db.Create(message).Error; err != nil {
		return nil, err
	}
	return message, nil
}

func (r *MessageRepository) GetMessagesByConversationID(conversationID uint, limit int, cursorID *uint) ([]domain.Message, error) {
	var messages []domain.Message

	fetch := limit + 1

	tx := r.db.Where("conversation_id = ?", conversationID).Order("created_at DESC").Limit(fetch)

	if cursorID != nil {
		tx = tx.Where("id < ?", *cursorID)
	}

	if err := tx.Find(&messages).Error; err != nil {
		return nil, err
	}

	return messages, nil
}
