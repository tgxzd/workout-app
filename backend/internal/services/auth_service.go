// internal/services/auth_service.go
package services

import (
    "errors"
    "time"
    "github.com/golang-jwt/jwt/v5"
    "github.com/tgxzd/workout-app/internal/models"
    "github.com/tgxzd/workout-app/internal/repositories"
    "golang.org/x/crypto/bcrypt"
)

type AuthService struct {
    userRepo  *repositories.UserRepository
    jwtSecret string
}

func NewAuthService(userRepo *repositories.UserRepository, jwtSecret string) *AuthService {
    return &AuthService{
        userRepo:  userRepo,
        jwtSecret: jwtSecret,
    }
}

func (s *AuthService) Register(email, password, name string) (*models.User, error) {
    // Check if user exists
    _, err := s.userRepo.FindByEmail(email)
    if err == nil {
        return nil, errors.New("user already exists")
    }
    
    // Hash password
    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    if err != nil {
        return nil, err
    }
    
    user := &models.User{
        Email:    email,
        Password: string(hashedPassword),
        Name:     name,
    }
    
    err = s.userRepo.Create(user)
    return user, err
}

func (s *AuthService) Login(email, password string) (string, error) {
    user, err := s.userRepo.FindByEmail(email)
    if err != nil {
        return "", errors.New("invalid credentials")
    }
    
    // Check password
    err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
    if err != nil {
        return "", errors.New("invalid credentials")
    }
    
    // Generate JWT
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
        "user_id": user.ID,
        "email":   user.Email,
        "exp":     time.Now().Add(time.Hour * 24 * 7).Unix(), // 7 days
    })
    
    return token.SignedString([]byte(s.jwtSecret))
}

func (s *AuthService) ValidateToken(tokenString string) (uint, error) {
    token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
        return []byte(s.jwtSecret), nil
    })
    
    if err != nil || !token.Valid {
        return 0, errors.New("invalid token")
    }
    
    claims, ok := token.Claims.(jwt.MapClaims)
    if !ok {
        return 0, errors.New("invalid token claims")
    }
    
    userID := uint(claims["user_id"].(float64))
    return userID, nil
}