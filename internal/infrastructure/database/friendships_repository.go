package database

import (
	"github.com/SultanAbbas0/chat-app/internal/domain"
	"gorm.io/gorm"
)

type FriendshipsRepository struct {
	db *gorm.DB
}

func NewFriendshipsRepository(db *gorm.DB) *FriendshipsRepository {
	return &FriendshipsRepository{db: db}
}

func (r *FriendshipsRepository) AddFriendTx(tx *gorm.DB, userID, friendID uint) error {
	return tx.Create(&domain.FriendshipRequest{FromUserID: userID, ToUserID: friendID}).Error
}

func (r *FriendshipsRepository) RemoveFriend(userID, friendID uint) error {
	return r.db.Unscoped().Model(&domain.FriendshipRequest{}).
		Where("(from_user_id = ? AND to_user_id = ?) OR (from_user_id = ? AND to_user_id = ?)",
			userID, friendID, friendID, userID).
		Delete(&domain.FriendshipRequest{}).Error
}

func (r *FriendshipsRepository) AcceptFriendRequestTx(tx *gorm.DB, requestID uint) error {
	return tx.Model(&domain.FriendshipRequest{}).Where("id = ?", requestID).Update("status", "accepted").Error
}

func (r *FriendshipsRepository) RejectFriendRequest(requestID uint) error {
	return r.db.Model(&domain.FriendshipRequest{}).Where("id = ?", requestID).Update("status", "rejected").Error
}

func (r *FriendshipsRepository) GetFriendshipRequestTx(tx *gorm.DB, requestID uint) (*domain.FriendshipRequest, error) {
	var request domain.FriendshipRequest
	err := tx.Where("id = ?", requestID).First(&request).Error
	return &request, err
}
func (r *FriendshipsRepository) GetRequests(userID uint) ([]domain.FriendshipRequest, error) {
	var requests []domain.FriendshipRequest
	err := r.db.Where("to_user_id = ? AND status = 'pending'", userID).Find(&requests).Error
	return requests, err
}

func (r *FriendshipsRepository) AreFriends(userID1, userID2 uint) (bool, error) {
	var count int64
	err := r.db.Model(&domain.FriendshipRequest{}).
		Where("((from_user_id = ? AND to_user_id = ?) OR (from_user_id = ? AND to_user_id = ?)) AND status = 'accepted'",
			userID1, userID2, userID2, userID1).
		Count(&count).Error
	return count > 0, err
}

func (r *FriendshipsRepository) PendingRequestExists(userID1, userID2 uint) (bool, error) {
	var count int64
	err := r.db.Model(&domain.FriendshipRequest{}).
		Where("((from_user_id = ? AND to_user_id = ?) OR (from_user_id = ? AND to_user_id = ?)) AND status = 'pending'",
			userID1, userID2, userID2, userID1).
		Count(&count).Error
	return count > 0, err
}

func (r *FriendshipsRepository) IncomingRequests(userID uint) ([]domain.FriendshipRequest, error) {
	var requests []domain.FriendshipRequest
	err := r.db.Where("to_user_id = ? AND status = 'pending'", userID).Find(&requests).Error
	return requests, err
}

func (r *FriendshipsRepository) GetFriends(userID uint) ([]domain.User, error) {
	var friends []domain.User
	err := r.db.
		Model(&domain.User{}).
		Preload("Profile").
		Joins("JOIN friendship_requests ON (friendship_requests.from_user_id = users.id OR friendship_requests.to_user_id = users.id) AND friendship_requests.status = 'accepted'").
		Where("friendship_requests.from_user_id = ? OR friendship_requests.to_user_id = ?", userID, userID).
		Where("users.id != ?", userID).
		Find(&friends).Error

	return friends, err
}
