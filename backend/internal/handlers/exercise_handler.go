// internal/handlers/exercise_handler.go
package handlers

import (
    "net/http"
    "strconv"
    "github.com/gin-gonic/gin"
    "github.com/tgxzd/workout-app/internal/services"
)

type ExerciseHandler struct {
    exerciseDBService *services.ExerciseDBService
}

func NewExerciseHandler(exerciseDBService *services.ExerciseDBService) *ExerciseHandler {
    return &ExerciseHandler{exerciseDBService: exerciseDBService}
}

func (h *ExerciseHandler) SearchExercises(c *gin.Context) {
    query := c.Query("q")
    limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
    offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
    
    result, err := h.exerciseDBService.SearchExercises(query, limit, offset)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, result)
}

func (h *ExerciseHandler) GetExerciseByID(c *gin.Context) {
    exerciseID := c.Param("id")
    
    exercise, err := h.exerciseDBService.GetExerciseByID(exerciseID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, exercise)
}

func (h *ExerciseHandler) GetExercisesByMuscle(c *gin.Context) {
    muscleName := c.Param("muscle")
    limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
    offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
    
    result, err := h.exerciseDBService.GetExercisesByMuscle(muscleName, limit, offset)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, result)
}