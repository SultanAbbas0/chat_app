package domain

import "gorm.io/gorm"

type Profile struct {
	gorm.Model
	UserID    uint   `gorm:"unique;not null"`
	Nickname  string `gorm:"size:100"`
	AvatarURL string `gorm:"size:255"`
	Bio       string `gorm:"type:text"`

	User User `gorm:"foreignKey:UserID;references:ID"`
}
