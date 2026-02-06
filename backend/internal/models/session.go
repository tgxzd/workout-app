// internal/models/session.go
package models

import "time"

type Session struct {
    ID          uint         `gorm:"primaryKey" json:"id"`
    UserID      uint         `gorm:"not null" json:"user_id"`
    User        User         `json:"user,omitempty"`
    WorkoutID   uint         `json:"workout_id"`
    Workout     Workout      `json:"workout,omitempty"`
    CompletedAt time.Time    `json:"completed_at"`
    Duration    int          `json:"duration"` // in minutes
    Notes       string       `json:"notes"`
    Sets        []SessionSet `json:"sets,omitempty"`
    CreatedAt   time.Time    `json:"created_at"`
}

type SessionSet struct {
    ID             uint    `gorm:"primaryKey" json:"id"`
    SessionID      uint    `gorm:"not null" json:"session_id"`
    ExerciseID     string  `gorm:"not null" json:"exercise_id"`
    SetNumber      int     `json:"set_number"`
    RepsCompleted  int     `json:"reps_completed"`
    WeightKg       float64 `json:"weight_kg"`
}
