// cmd/api/main.go
package main

import (
    "log"
    "github.com/gin-gonic/gin"
    "github.com/tgxzd/workout-app/internal/config"
    "github.com/tgxzd/workout-app/internal/handlers"
    "github.com/tgxzd/workout-app/internal/middleware"
    "github.com/tgxzd/workout-app/internal/repositories"
    "github.com/tgxzd/workout-app/internal/services"
)

func main() {
    // Load config
    cfg, err := config.Load()
    if err != nil {
        log.Fatal("Failed to load config:", err)
    }
    
    // Setup database
    db, err := repositories.NewDatabase(cfg)
    if err != nil {
        log.Fatal("Failed to connect to database:", err)
    }
    
    // Initialize repositories
    userRepo := repositories.NewUserRepository(db)
    workoutRepo := repositories.NewWorkoutRepository(db)
    sessionRepo := repositories.NewSessionRepository(db)
    
    // Initialize services
    authService := services.NewAuthService(userRepo, cfg.JWTSecret)
    exerciseDBService := services.NewExerciseDBService(cfg.ExerciseDBURL)
    workoutService := services.NewWorkoutService(workoutRepo)
    sessionService := services.NewSessionService(sessionRepo)
    
    // Initialize handlers
    authHandler := handlers.NewAuthHandler(authService)
    exerciseHandler := handlers.NewExerciseHandler(exerciseDBService)
    workoutHandler := handlers.NewWorkoutHandler(workoutService)
    sessionHandler := handlers.NewSessionHandler(sessionService)
    
    // Setup router
    r := gin.Default()
    
    // Public routes
    r.POST("/auth/register", authHandler.Register)
    r.POST("/auth/login", authHandler.Login)
    
    // Protected routes
    api := r.Group("/api")
    api.Use(middleware.AuthMiddleware(authService))
    {
        // Exercise routes
        api.GET("/exercises/search", exerciseHandler.SearchExercises)
        api.GET("/exercises/:id", exerciseHandler.GetExerciseByID)
        api.GET("/exercises/muscle/:muscle", exerciseHandler.GetExercisesByMuscle)
        
        // Workout routes
        api.POST("/workouts", workoutHandler.CreateWorkout)
        api.GET("/workouts", workoutHandler.GetUserWorkouts)
        api.GET("/workouts/:id", workoutHandler.GetWorkout)
        api.PUT("/workouts/:id", workoutHandler.UpdateWorkout)
        api.DELETE("/workouts/:id", workoutHandler.DeleteWorkout)
        
        // Session routes
        api.POST("/sessions", sessionHandler.LogSession)
        api.GET("/sessions", sessionHandler.GetUserSessions)
        api.GET("/sessions/:id", sessionHandler.GetSession)
    }
    
    // Start server
    log.Printf("Server starting on port %s", cfg.Port)
    if err := r.Run(":" + cfg.Port); err != nil {
        log.Fatal("Failed to start server:", err)
    }
}