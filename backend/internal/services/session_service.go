// internal/services/session_service.go
package services

import (
    "github.com/tgxzd/workout-app/internal/models"
    "github.com/tgxzd/workout-app/internal/repositories"
)

type SessionService struct {
    sessionRepo *repositories.SessionRepository
}

func NewSessionService(sessionRepo *repositories.SessionRepository) *SessionService {
    return &SessionService{sessionRepo: sessionRepo}
}

func (s *SessionService) LogSession(session *models.Session) error {
    return s.sessionRepo.Create(session)
}

func (s *SessionService) GetUserSessions(userID uint, limit, offset int) ([]models.Session, error) {
    return s.sessionRepo.FindByUserID(userID, limit, offset)
}

func (s *SessionService) GetSessionByID(id uint) (*models.Session, error) {
    return s.sessionRepo.FindByID(id)
}