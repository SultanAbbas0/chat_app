package domain

import "gorm.io/gorm"

type FriendshipRequest struct {
	gorm.Model
	FromUserID uint   `gorm:"not null"`
	ToUserID   uint   `gorm:"not null"`
	Status     string `gorm:"type:varchar(20);default:'pending'"`
}
