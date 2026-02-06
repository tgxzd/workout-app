// internal/services/workout_service.go
package services

import (
    "errors"
    "github.com/tgxzd/workout-app/internal/models"
    "github.com/tgxzd/workout-app/internal/repositories"
)

type WorkoutService struct {
    workoutRepo *repositories.WorkoutRepository
}

func NewWorkoutService(workoutRepo *repositories.WorkoutRepository) *WorkoutService {
    return &WorkoutService{workoutRepo: workoutRepo}
}

func (s *WorkoutService) CreateWorkout(userID uint, name, description string, exercises []models.WorkoutExercise) (*models.Workout, error) {
    workout := &models.Workout{
        UserID:      userID,
        Name:        name,
        Description: description,
        Exercises:   exercises,
    }
    
    err := s.workoutRepo.Create(workout)
    return workout, err
}

func (s *WorkoutService) GetUserWorkouts(userID uint) ([]models.Workout, error) {
    return s.workoutRepo.FindByUserID(userID)
}

func (s *WorkoutService) GetWorkoutByID(id, userID uint) (*models.Workout, error) {
    workout, err := s.workoutRepo.FindByID(id)
    if err != nil {
        return nil, err
    }
    
    if workout.UserID != userID {
        return nil, errors.New("unauthorized")
    }
    
    return workout, nil
}

func (s *WorkoutService) UpdateWorkout(id, userID uint, name, description string, exercises []models.WorkoutExercise) error {
    workout, err := s.GetWorkoutByID(id, userID)
    if err != nil {
        return err
    }
    
    workout.Name = name
    workout.Description = description
    workout.Exercises = exercises
    
    return s.workoutRepo.Update(workout)
}

func (s *WorkoutService) DeleteWorkout(id, userID uint) error {
    _, err := s.GetWorkoutByID(id, userID)
    if err != nil {
        return err
    }
    
    return s.workoutRepo.Delete(id)
}