// internal/repositories/database.go
package repositories

import (
    "fmt"
    "github.com/tgxzd/workout-app/internal/config"
    "github.com/tgxzd/workout-app/internal/models"
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
)

func NewDatabase(cfg *config.Config) (*gorm.DB, error) {
    dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
        cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort)
    
    db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
    if err != nil {
        return nil, err
    }
    
    // Auto migrate tables
    err = db.AutoMigrate(
        &models.User{},
        &models.Workout{},
        &models.WorkoutExercise{},
        &models.Session{},
        &models.SessionSet{},
    )
    
    return db, err
}