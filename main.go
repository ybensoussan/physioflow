package main

import (
	"log"
	"net/http"
	"os"

	"physio/internal/config"
	"physio/internal/db"
	"physio/internal/handlers"
)

func main() {
	cfg := config.Load()

	store, err := db.New(cfg.DBPath)
	if err != nil {
		log.Fatalf("db: %v", err)
	}

	if err := os.MkdirAll(cfg.UploadsDir, 0755); err != nil {
		log.Fatalf("uploads dir: %v", err)
	}

	h := &handlers.Handler{
		Store:      store,
		UploadsDir: cfg.UploadsDir,
	}

	mux := http.NewServeMux()

	// Pathologies
	mux.HandleFunc("GET /api/pathologies", h.ListPathologies)
	mux.HandleFunc("POST /api/pathologies", h.CreatePathology)
	mux.HandleFunc("GET /api/pathologies/{id}", h.GetPathology)
	mux.HandleFunc("PUT /api/pathologies/{id}", h.UpdatePathology)
	mux.HandleFunc("DELETE /api/pathologies/{id}", h.DeletePathology)

	// Exercises
	mux.HandleFunc("GET /api/exercises", h.ListExercises)
	mux.HandleFunc("POST /api/exercises", h.CreateExercise)
	mux.HandleFunc("PUT /api/exercises/reorder", h.ReorderExercises)
	mux.HandleFunc("GET /api/exercises/{id}", h.GetExercise)
	mux.HandleFunc("PUT /api/exercises/{id}", h.UpdateExercise)
	mux.HandleFunc("PATCH /api/exercises/{id}", h.PatchExercise)
	mux.HandleFunc("DELETE /api/exercises/{id}", h.DeleteExercise)

	// Instructions
	mux.HandleFunc("POST /api/exercises/{id}/instructions", h.AddInstruction)
	mux.HandleFunc("PUT /api/exercises/{id}/instructions/{iid}", h.UpdateInstruction)
	mux.HandleFunc("DELETE /api/exercises/{id}/instructions/{iid}", h.DeleteInstruction)

	// Exercise ↔ Pathology links
	mux.HandleFunc("POST /api/exercises/{id}/pathologies", h.AddExercisePathology)
	mux.HandleFunc("DELETE /api/exercises/{id}/pathologies/{name}", h.RemoveExercisePathology)

	// Plans
	mux.HandleFunc("GET /api/plans", h.ListPlans)
	mux.HandleFunc("POST /api/plans", h.CreatePlan)
	mux.HandleFunc("PUT /api/plans/reorder", h.ReorderPlans)
	mux.HandleFunc("GET /api/plans/{id}", h.GetPlan)
	mux.HandleFunc("PUT /api/plans/{id}", h.UpdatePlan)
	mux.HandleFunc("PATCH /api/plans/{id}", h.PatchPlan)
	mux.HandleFunc("DELETE /api/plans/{id}", h.DeletePlan)

	// Plan Exercises
	mux.HandleFunc("GET /api/plans/{id}/exercises", h.ListPlanExercises)
	mux.HandleFunc("POST /api/plans/{id}/exercises", h.AddPlanExercise)
	mux.HandleFunc("PUT /api/plans/{id}/exercises/reorder", h.ReorderPlanExercises)
	mux.HandleFunc("PUT /api/plans/{id}/exercises/{peid}", h.UpdatePlanExercise)
	mux.HandleFunc("DELETE /api/plans/{id}/exercises/{peid}", h.RemovePlanExercise)

	// Image search
	mux.HandleFunc("GET /api/images/search", h.SearchImages)

	// Upload
	mux.HandleFunc("POST /api/upload", h.Upload)

	// Settings
	mux.HandleFunc("GET /api/settings", h.GetSettings)
	mux.HandleFunc("PUT /api/settings", h.UpdateSettings)
	mux.HandleFunc("GET /api/models", h.GetModels)

	// Translations
	mux.HandleFunc("POST /api/exercises/{id}/translate", h.TranslateExercise)
	mux.HandleFunc("PUT /api/exercises/{id}/translations", h.SaveTranslations)

	// Static files
	mux.Handle("/uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir(cfg.UploadsDir))))
	mux.Handle("/", http.FileServer(http.Dir("./static")))

	log.Printf("PhysioFlow listening on http://localhost:%s", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, mux); err != nil {
		log.Fatal(err)
	}
}
