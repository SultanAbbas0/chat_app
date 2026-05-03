package domain

type ConversationUser struct {
	// composite primary key
	UserID         uint `gorm:"primaryKey"`
	ConversationID uint `gorm:"primaryKey"`
}
