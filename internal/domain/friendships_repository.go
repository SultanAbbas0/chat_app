package domain

import (
	"gorm.io/gorm"
)

type FriendshipsRepository interface {
	AddFriendTx(tx *gorm.DB, userID, friendID uint) error
	RemoveFriend(userID, friendID uint) error
	AcceptFriendRequest(requestID uint) error
	RejectFriendRequest(requestID uint) error
	GetRequests(userID uint) ([]FriendshipRequest, error)
	AreFriends(userID1, userID2 uint) (bool, error)
	// GetFriends(userID uint) ([]User, error)
}
