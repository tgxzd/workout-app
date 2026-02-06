// internal/models/workout.go
package models

import "time"

type Workout struct {
    ID          uint              `gorm:"primaryKey" json:"id"`
    UserID      uint              `gorm:"not null" json:"user_id"`
    User        User              `json:"user,omitempty"`
    Name        string            `gorm:"not null" json:"name"`
    Description string            `json:"description"`
    Exercises   []WorkoutExercise `json:"exercises,omitempty"`
    CreatedAt   time.Time         `json:"created_at"`
    UpdatedAt   time.Time         `json:"updated_at"`
}

type WorkoutExercise struct {
    ID          uint   `gorm:"primaryKey" json:"id"`
    WorkoutID   uint   `gorm:"not null" json:"workout_id"`
    ExerciseID  string `gorm:"not null" json:"exercise_id"` // From ExerciseDB
    Sets        int    `json:"sets"`
    Reps        int    `json:"reps"`
    RestSeconds int    `json:"rest_seconds"`
    Order       int    `json:"order"`
}
