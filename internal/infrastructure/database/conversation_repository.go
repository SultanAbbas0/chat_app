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

	conversation := &domain.Conversation{Title: "New Conversation", Type: "private", Users: users}
	if err := tx.Create(conversation).Error; err != nil {
		return nil, err
	}

	return conversation, nil
}

func (r *ConversationRepository) ConversationExistsTx(tx *gorm.DB, userID1, userID2 uint) (bool, error) {
	var count int64

	err := tx.
		Table("conversation_users cu1").
		Joins("JOIN conversation_users cu2 ON cu2.conversation_id = cu1.conversation_id").
		Where("cu1.user_id = ?", userID1).
		Where("cu2.user_id = ?", userID2).
		Count(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (r *ConversationRepository) GetPrivateConversationID(userID1, userID2 uint) (*domain.Conversation, error) {
	var conversation domain.Conversation
	err := r.db.
		Table("conversations c").
		Joins("JOIN conversation_users cu1 ON cu1.conversation_id = c.id").
		Joins("JOIN conversation_users cu2 ON cu2.conversation_id = c.id").
		Where("cu1.user_id = ?", userID1).
		Where("cu2.user_id = ?", userID2).
		First(&conversation).Error
	if err != nil {
		return nil, err
	}
	return &conversation, nil
}

func (r *ConversationRepository) ChangeConversationTitle(conversationID uint, newTitle string) error {
	return r.db.Model(&domain.Conversation{}).Where("id = ?", conversationID).Update("title", newTitle).Error
}
