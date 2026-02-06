// internal/handlers/workout_handler.go
package handlers

import (
    "net/http"
    "strconv"
    "github.com/gin-gonic/gin"
    "github.com/tgxzd/workout-app/internal/models"
    "github.com/tgxzd/workout-app/internal/services"
)

type WorkoutHandler struct {
    workoutService *services.WorkoutService
}

func NewWorkoutHandler(workoutService *services.WorkoutService) *WorkoutHandler {
    return &WorkoutHandler{workoutService: workoutService}
}

type CreateWorkoutRequest struct {
    Name        string                  `json:"name" binding:"required"`
    Description string                  `json:"description"`
    Exercises   []models.WorkoutExercise `json:"exercises" binding:"required"`
}

func (h *WorkoutHandler) CreateWorkout(c *gin.Context) {
    userID := c.GetUint("user_id")
    
    var req CreateWorkoutRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    workout, err := h.workoutService.CreateWorkout(userID, req.Name, req.Description, req.Exercises)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusCreated, workout)
}

func (h *WorkoutHandler) GetUserWorkouts(c *gin.Context) {
    userID := c.GetUint("user_id")
    
    workouts, err := h.workoutService.GetUserWorkouts(userID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, workouts)
}

func (h *WorkoutHandler) GetWorkout(c *gin.Context) {
    userID := c.GetUint("user_id")
    workoutID, _ := strconv.ParseUint(c.Param("id"), 10, 32)
    
    workout, err := h.workoutService.GetWorkoutByID(uint(workoutID), userID)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, workout)
}

func (h *WorkoutHandler) UpdateWorkout(c *gin.Context) {
    userID := c.GetUint("user_id")
    workoutID, _ := strconv.ParseUint(c.Param("id"), 10, 32)
    
    var req CreateWorkoutRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    err := h.workoutService.UpdateWorkout(uint(workoutID), userID, req.Name, req.Description, req.Exercises)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{"message": "workout updated"})
}

func (h *WorkoutHandler) DeleteWorkout(c *gin.Context) {
    userID := c.GetUint("user_id")
    workoutID, _ := strconv.ParseUint(c.Param("id"), 10, 32)
    
    err := h.workoutService.DeleteWorkout(uint(workoutID), userID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{"message": "workout deleted"})
}