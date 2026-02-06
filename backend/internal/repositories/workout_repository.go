// internal/repositories/workout_repository.go
package repositories

import (
    "github.com/tgxzd/workout-app/internal/models"
    "gorm.io/gorm"
)

type WorkoutRepository struct {
    db *gorm.DB
}

func NewWorkoutRepository(db *gorm.DB) *WorkoutRepository {
    return &WorkoutRepository{db: db}
}

func (r *WorkoutRepository) Create(workout *models.Workout) error {
    return r.db.Create(workout).Error
}

func (r *WorkoutRepository) FindByUserID(userID uint) ([]models.Workout, error) {
    var workouts []models.Workout
    err := r.db.Where("user_id = ?", userID).Preload("Exercises").Find(&workouts).Error
    return workouts, err
}

func (r *WorkoutRepository) FindByID(id uint) (*models.Workout, error) {
    var workout models.Workout
    err := r.db.Preload("Exercises").First(&workout, id).Error
    return &workout, err
}

func (r *WorkoutRepository) Update(workout *models.Workout) error {
    return r.db.Save(workout).Error
}

func (r *WorkoutRepository) Delete(id uint) error {
    return r.db.Delete(&models.Workout{}, id).Error
}