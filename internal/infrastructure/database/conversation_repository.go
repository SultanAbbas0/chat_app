package database

import (
	"github.com/SultanAbbas0/chat-app/internal/domain"
	"gorm.io/gorm"
)

type ConversationRepository struct {
	db *gorm.DB
}

func NewConversationRepository(db *gorm.DB) *ConversationRepository {
	return &ConversationRepository{db: db}
}

func (r *ConversationRepository) CreateConversationTx(tx *gorm.DB, participantIDs []uint) (*domain.Conversation, error) {
	var users []domain.User
	if err := tx.Where("id IN ?", participantIDs).Find(&users).Error; err != nil {
		return nil, err
	}
	conversation := &domain.Conversation{Title: "New Conversation", Users: users}
	if err := tx.Create(conversation).Error; err != nil {
		return nil, err
	}
	return conversation, nil
}
