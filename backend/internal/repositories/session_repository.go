// internal/repositories/session_repository.go
package repositories

import (
    "github.com/tgxzd/workout-app/internal/models"
    "gorm.io/gorm"
)

type SessionRepository struct {
    db *gorm.DB
}

func NewSessionRepository(db *gorm.DB) *SessionRepository {
    return &SessionRepository{db: db}
}

func (r *SessionRepository) Create(session *models.Session) error {
    return r.db.Create(session).Error
}

func (r *SessionRepository) FindByUserID(userID uint, limit, offset int) ([]models.Session, error) {
    var sessions []models.Session
    err := r.db.Where("user_id = ?", userID).
        Preload("Sets").
        Order("completed_at DESC").
        Limit(limit).
        Offset(offset).
        Find(&sessions).Error
    return sessions, err
}

func (r *SessionRepository) FindByID(id uint) (*models.Session, error) {
    var session models.Session
    err := r.db.Preload("Sets").First(&session, id).Error
    return &session, err
}