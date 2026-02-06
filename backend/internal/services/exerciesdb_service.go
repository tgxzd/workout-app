// internal/services/exercisedb_service.go
package services

import (
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "net/url"
    "github.com/tgxzd/workout-app/internal/models"
)

type ExerciseDBService struct {
    baseURL string
    client  *http.Client
}

func NewExerciseDBService(baseURL string) *ExerciseDBService {
    return &ExerciseDBService{
        baseURL: baseURL,
        client:  &http.Client{},
    }
}

func (s *ExerciseDBService) SearchExercises(query string, limit, offset int) (*models.ExerciseResponse, error) {
    params := url.Values{}
    params.Add("q", query)
    params.Add("limit", fmt.Sprintf("%d", limit))
    params.Add("offset", fmt.Sprintf("%d", offset))
    
    url := fmt.Sprintf("%s/exercises/search?%s", s.baseURL, params.Encode())
    
    resp, err := s.client.Get(url)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    
    body, err := io.ReadAll(resp.Body)
    if err != nil {
        return nil, err
    }
    
    var result models.ExerciseResponse
    err = json.Unmarshal(body, &result)
    return &result, err
}

func (s *ExerciseDBService) GetExerciseByID(exerciseID string) (*models.Exercise, error) {
    url := fmt.Sprintf("%s/exercises/%s", s.baseURL, exerciseID)
    
    resp, err := s.client.Get(url)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    
    body, err := io.ReadAll(resp.Body)
    if err != nil {
        return nil, err
    }
    
    var exercise models.Exercise
    err = json.Unmarshal(body, &exercise)
    return &exercise, err
}

func (s *ExerciseDBService) GetExercisesByMuscle(muscleName string, limit, offset int) (*models.ExerciseResponse, error) {
    params := url.Values{}
    params.Add("limit", fmt.Sprintf("%d", limit))
    params.Add("offset", fmt.Sprintf("%d", offset))
    
    url := fmt.Sprintf("%s/muscles/%s/exercises?%s", s.baseURL, muscleName, params.Encode())
    
    resp, err := s.client.Get(url)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    
    body, err := io.ReadAll(resp.Body)
    if err != nil {
        return nil, err
    }
    
    var result models.ExerciseResponse
    err = json.Unmarshal(body, &result)
    return &result, err
}