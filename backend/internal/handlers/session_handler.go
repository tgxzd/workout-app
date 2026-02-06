// internal/handlers/session_handler.go
package handlers

import (
    "net/http"
    "strconv"
    "github.com/gin-gonic/gin"
    "github.com/tgxzd/workout-app/internal/models"
    "github.com/tgxzd/workout-app/internal/services"
)

type SessionHandler struct {
    sessionService *services.SessionService
}

func NewSessionHandler(sessionService *services.SessionService) *SessionHandler {
    return &SessionHandler{sessionService: sessionService}
}

type LogSessionRequest struct {
    WorkoutID uint               `json:"workout_id"`
    Duration  int                `json:"duration"`
    Notes     string             `json:"notes"`
    Sets      []models.SessionSet `json:"sets" binding:"required"`
}

func (h *SessionHandler) LogSession(c *gin.Context) {
    userID := c.GetUint("user_id")
    
    var req LogSessionRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    session := &models.Session{
        UserID:    userID,
        WorkoutID: req.WorkoutID,
        Duration:  req.Duration,
        Notes:     req.Notes,
        Sets:      req.Sets,
    }
    
    err := h.sessionService.LogSession(session)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusCreated, session)
}

func (h *SessionHandler) GetUserSessions(c *gin.Context) {
    userID := c.GetUint("user_id")
    limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
    offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
    
    sessions, err := h.sessionService.GetUserSessions(userID, limit, offset)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, sessions)
}

func (h *SessionHandler) GetSession(c *gin.Context) {
    sessionID, _ := strconv.ParseUint(c.Param("id"), 10, 32)
    
    session, err := h.sessionService.GetSessionByID(uint(sessionID))
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, session)
}