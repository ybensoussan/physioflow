package models

import "time"

type Pathology struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	BodyRegion    string `json:"body_region"` // knee, shoulder, spine, hip, ankle, neck, wrist, general
	SortOrder     int    `json:"sort_order"`
	ExerciseCount int    `json:"exercise_count,omitempty"`
}

type Exercise struct {
	ID            int64     `json:"id"`
	Title         string    `json:"title"`
	TitleNL       string    `json:"title_nl"`
	Description   string    `json:"description"`
	DescriptionNL string    `json:"description_nl"`
	ImageURL      string    `json:"image_url"`
	Sets          int       `json:"sets"`
	Reps          int       `json:"reps"`
	DurationSec   int       `json:"duration_sec"` // 0 = reps-based
	RestSec       int       `json:"rest_sec"`
	Difficulty    string    `json:"difficulty"` // easy, medium, hard
	Phase         string    `json:"phase"`      // acute, subacute, functional
	Notes         string    `json:"notes"`
	NotesNL       string    `json:"notes_nl"`
	Favorited     bool      `json:"favorited"`
	SortOrder     int       `json:"sort_order"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	Instructions []Instruction `json:"instructions,omitempty"`
	Pathologies  []string      `json:"pathologies,omitempty"`
}

type Instruction struct {
	ID         int64  `json:"id"`
	ExerciseID int64  `json:"exercise_id"`
	StepNumber int    `json:"step_number"`
	Text       string `json:"text"`
	TextNL     string `json:"text_nl"`
}

// Request/response types

type CreatePathologyRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	BodyRegion  string `json:"body_region"`
}

type CreateExerciseRequest struct {
	Title         string             `json:"title"`
	TitleNL       string             `json:"title_nl"`
	Description   string             `json:"description"`
	DescriptionNL string             `json:"description_nl"`
	ImageURL      string             `json:"image_url"`
	Sets          int                `json:"sets"`
	Reps          int                `json:"reps"`
	DurationSec   int                `json:"duration_sec"`
	RestSec       int                `json:"rest_sec"`
	Difficulty    string             `json:"difficulty"`
	Phase         string             `json:"phase"`
	Notes         string             `json:"notes"`
	NotesNL       string             `json:"notes_nl"`
	Instructions  []InstructionInput `json:"instructions"`
	Pathologies   []string           `json:"pathologies"`
}

type InstructionInput struct {
	StepNumber int    `json:"step_number"`
	Text       string `json:"text"`
	TextNL     string `json:"text_nl"`
}

type PatchRequest struct {
	Field string      `json:"field"`
	Value interface{} `json:"value"`
}

type ReorderRequest struct {
	IDs []int64 `json:"ids"`
}

type ExerciseFilter struct {
	Pathology  string
	Phase      string
	Difficulty string
	Query      string
}

type Plan struct {
	ID            int64     `json:"id"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	PatientName   string    `json:"patient_name"`
	SortOrder     int       `json:"sort_order"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	ExerciseCount int       `json:"exercise_count,omitempty"`
}

type PlanExercise struct {
	ID         int64  `json:"id"`
	PlanID     int64  `json:"plan_id"`
	ExerciseID int64  `json:"exercise_id"`
	SortOrder    int `json:"sort_order"`
	TimesPerDay  int `json:"times_per_day"`
	// From base exercise (JOIN)
	Title       string   `json:"title"`
	ImageURL    string   `json:"image_url"`
	Phase       string   `json:"phase"`
	Difficulty  string   `json:"difficulty"`
	Pathologies []string `json:"pathologies,omitempty"`
	BaseSets        int    `json:"base_sets"`
	BaseReps        int    `json:"base_reps"`
	BaseDurationSec int    `json:"base_duration_sec"`
	BaseRestSec     int    `json:"base_rest_sec"`
	BaseNotes       string `json:"base_notes"`
	// Override fields (nil = not overridden)
	SetsOverride        *int    `json:"sets_override"`
	RepsOverride        *int    `json:"reps_override"`
	DurationSecOverride *int    `json:"duration_sec_override"`
	RestSecOverride     *int    `json:"rest_sec_override"`
	NotesOverride       *string `json:"notes_override"`
	// Computed effective values
	Sets        int    `json:"sets"`
	Reps        int    `json:"reps"`
	DurationSec int    `json:"duration_sec"`
	RestSec     int    `json:"rest_sec"`
	Notes       string `json:"notes"`
	IsModified  bool   `json:"is_modified"`
}

type CreatePlanRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	PatientName string `json:"patient_name"`
}

type AddPlanExerciseRequest struct {
	ExerciseID int64 `json:"exercise_id"`
}

type UpdatePlanExerciseRequest struct {
	TimesPerDay         *int    `json:"times_per_day"`
	SetsOverride        *int    `json:"sets_override"`
	RepsOverride        *int    `json:"reps_override"`
	DurationSecOverride *int    `json:"duration_sec_override"`
	RestSecOverride     *int    `json:"rest_sec_override"`
	NotesOverride       *string `json:"notes_override"`
}

type UploadResponse struct {
	URL string `json:"url"`
}

type APIResponse struct {
	Data  interface{} `json:"data"`
	Error *string     `json:"error"`
}

type Settings struct {
	AIProvider      string `json:"ai_provider"`       // "anthropic" | "gemini"
	AnthropicAPIKey string `json:"anthropic_api_key"`
	GeminiAPIKey    string `json:"gemini_api_key"`
	Model           string `json:"model"`
}

type TranslateRequest struct {
	Direction string `json:"direction"` // "en_to_nl" | "nl_to_en"
}

type SaveTranslationsRequest struct {
	Direction     string                   `json:"direction"`
	Title         string                   `json:"title,omitempty"`
	TitleNL       string                   `json:"title_nl,omitempty"`
	Description   string                   `json:"description,omitempty"`
	DescriptionNL string                   `json:"description_nl,omitempty"`
	Notes         string                   `json:"notes,omitempty"`
	NotesNL       string                   `json:"notes_nl,omitempty"`
	Instructions  []TranslationInstruction `json:"instructions,omitempty"`
}

type TranslationInstruction struct {
	ID     int64  `json:"id"`
	Text   string `json:"text,omitempty"`
	TextNL string `json:"text_nl,omitempty"`
}
