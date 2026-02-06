// internal/models/exercise.go (for ExerciseDB response)
package models

type Exercise struct {
    ExerciseID       string   `json:"exerciseId"`
    Name             string   `json:"name"`
    GifURL           string   `json:"gifUrl"`
    TargetMuscles    []string `json:"targetMuscles"`
    BodyParts        []string `json:"bodyParts"`
    Equipments       []string `json:"equipments"`
    SecondaryMuscles []string `json:"secondaryMuscles"`
    Instructions     []string `json:"instructions"`
}

type ExerciseResponse struct {
    Success  bool     `json:"success"`
    Metadata Metadata `json:"metadata"`
    Data     []Exercise `json:"data"`
}

type Metadata struct {
    TotalExercises int    `json:"totalExercises"`
    TotalPages     int    `json:"totalPages"`
    CurrentPage    int    `json:"currentPage"`
    PreviousPage   string `json:"previousPage"`
    NextPage       string `json:"nextPage"`
}
