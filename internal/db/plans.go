package db

import (
	"database/sql"
	"physio/internal/models"
)

// ── Plans ─────────────────────────────────────────────────────────────────────

func (s *Store) ListPlans() ([]models.Plan, error) {
	rows, err := s.db.Query(`
		SELECT p.id, p.name, p.description, p.patient_name, p.sort_order,
		       p.created_at, p.updated_at,
		       COUNT(pe.id) as exercise_count
		FROM plans p
		LEFT JOIN plan_exercises pe ON p.id = pe.plan_id
		GROUP BY p.id
		ORDER BY p.sort_order ASC, p.id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var plans []models.Plan
	for rows.Next() {
		var p models.Plan
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.PatientName,
			&p.SortOrder, &p.CreatedAt, &p.UpdatedAt, &p.ExerciseCount); err != nil {
			return nil, err
		}
		plans = append(plans, p)
	}
	return plans, rows.Err()
}

func (s *Store) GetPlan(id int64) (*models.Plan, error) {
	p := &models.Plan{}
	err := s.db.QueryRow(`
		SELECT p.id, p.name, p.description, p.patient_name, p.sort_order,
		       p.created_at, p.updated_at,
		       COUNT(pe.id) as exercise_count
		FROM plans p
		LEFT JOIN plan_exercises pe ON p.id = pe.plan_id
		WHERE p.id = ?
		GROUP BY p.id`, id).Scan(
		&p.ID, &p.Name, &p.Description, &p.PatientName,
		&p.SortOrder, &p.CreatedAt, &p.UpdatedAt, &p.ExerciseCount)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return p, err
}

func (s *Store) CreatePlan(req models.CreatePlanRequest) (*models.Plan, error) {
	res, err := s.db.Exec(`
		INSERT INTO plans (name, description, patient_name) VALUES (?, ?, ?)`,
		req.Name, req.Description, req.PatientName)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return s.GetPlan(id)
}

func (s *Store) UpdatePlan(id int64, req models.CreatePlanRequest) (*models.Plan, error) {
	_, err := s.db.Exec(`
		UPDATE plans SET name=?, description=?, patient_name=?, updated_at=CURRENT_TIMESTAMP
		WHERE id=?`,
		req.Name, req.Description, req.PatientName, id)
	if err != nil {
		return nil, err
	}
	return s.GetPlan(id)
}

func (s *Store) PatchPlan(id int64, field string, value interface{}) error {
	allowed := map[string]bool{"name": true, "description": true, "patient_name": true}
	if !allowed[field] {
		return nil
	}
	_, err := s.db.Exec(
		`UPDATE plans SET `+field+`=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`,
		value, id)
	return err
}

func (s *Store) DeletePlan(id int64) error {
	_, err := s.db.Exec(`DELETE FROM plans WHERE id=?`, id)
	return err
}

func (s *Store) ReorderPlans(ids []int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for i, id := range ids {
		if _, err = tx.Exec(`UPDATE plans SET sort_order=? WHERE id=?`, i, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ── Plan Exercises ─────────────────────────────────────────────────────────────

func (s *Store) ListPlanExercises(planID int64) ([]models.PlanExercise, error) {
	rows, err := s.db.Query(`
		SELECT pe.id, pe.plan_id, pe.exercise_id, pe.sort_order, pe.times_per_day,
		       e.title, e.image_url, e.phase, e.difficulty,
		       e.sets, e.reps, e.duration_sec, e.rest_sec, e.notes,
		       pe.sets_override, pe.reps_override, pe.duration_sec_override,
		       pe.rest_sec_override, pe.notes_override
		FROM plan_exercises pe
		JOIN exercises e ON pe.exercise_id = e.id
		WHERE pe.plan_id = ?
		ORDER BY pe.sort_order ASC, pe.id ASC`, planID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.PlanExercise
	for rows.Next() {
		var pe models.PlanExercise
		var setsOv, repsOv, durOv, restOv sql.NullInt64
		var notesOv sql.NullString

		if err := rows.Scan(
			&pe.ID, &pe.PlanID, &pe.ExerciseID, &pe.SortOrder, &pe.TimesPerDay,
			&pe.Title, &pe.ImageURL, &pe.Phase, &pe.Difficulty,
			&pe.BaseSets, &pe.BaseReps, &pe.BaseDurationSec, &pe.BaseRestSec, &pe.BaseNotes,
			&setsOv, &repsOv, &durOv, &restOv, &notesOv,
		); err != nil {
			return nil, err
		}

		if setsOv.Valid {
			v := int(setsOv.Int64)
			pe.SetsOverride = &v
		}
		if repsOv.Valid {
			v := int(repsOv.Int64)
			pe.RepsOverride = &v
		}
		if durOv.Valid {
			v := int(durOv.Int64)
			pe.DurationSecOverride = &v
		}
		if restOv.Valid {
			v := int(restOv.Int64)
			pe.RestSecOverride = &v
		}
		if notesOv.Valid {
			pe.NotesOverride = &notesOv.String
		}

		// Compute effective values
		pe.Sets = pe.BaseSets
		if pe.SetsOverride != nil {
			pe.Sets = *pe.SetsOverride
		}
		pe.Reps = pe.BaseReps
		if pe.RepsOverride != nil {
			pe.Reps = *pe.RepsOverride
		}
		pe.DurationSec = pe.BaseDurationSec
		if pe.DurationSecOverride != nil {
			pe.DurationSec = *pe.DurationSecOverride
		}
		pe.RestSec = pe.BaseRestSec
		if pe.RestSecOverride != nil {
			pe.RestSec = *pe.RestSecOverride
		}
		pe.Notes = pe.BaseNotes
		if pe.NotesOverride != nil {
			pe.Notes = *pe.NotesOverride
		}

		pe.IsModified = pe.SetsOverride != nil || pe.RepsOverride != nil ||
			pe.DurationSecOverride != nil || pe.RestSecOverride != nil || pe.NotesOverride != nil

		items = append(items, pe)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()

	// Load pathologies per exercise
	for i := range items {
		items[i].Pathologies, _ = s.GetExercisePathologies(items[i].ExerciseID)
	}
	return items, nil
}

func (s *Store) AddPlanExercise(planID int64, req models.AddPlanExerciseRequest) (*models.PlanExercise, error) {
	// Determine next sort_order
	var maxOrder int
	s.db.QueryRow(`SELECT COALESCE(MAX(sort_order), -1) FROM plan_exercises WHERE plan_id=?`, planID).Scan(&maxOrder) //nolint:errcheck

	res, err := s.db.Exec(`
		INSERT INTO plan_exercises (plan_id, exercise_id, sort_order) VALUES (?, ?, ?)`,
		planID, req.ExerciseID, maxOrder+1)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()

	// Return the newly added item by fetching the whole list and picking the one with this id
	items, err := s.ListPlanExercises(planID)
	if err != nil {
		return nil, err
	}
	for i := range items {
		if items[i].ID == id {
			return &items[i], nil
		}
	}
	return nil, nil
}

func (s *Store) UpdatePlanExercise(planID, peID int64, req models.UpdatePlanExerciseRequest) (*models.PlanExercise, error) {
	timesPerDay := 1
	if req.TimesPerDay != nil && *req.TimesPerDay > 0 {
		timesPerDay = *req.TimesPerDay
	}
	_, err := s.db.Exec(`
		UPDATE plan_exercises SET
		    times_per_day=?,
		    sets_override=?, reps_override=?, duration_sec_override=?,
		    rest_sec_override=?, notes_override=?
		WHERE id=? AND plan_id=?`,
		timesPerDay,
		nullableInt(req.SetsOverride), nullableInt(req.RepsOverride),
		nullableInt(req.DurationSecOverride), nullableInt(req.RestSecOverride),
		nullableString(req.NotesOverride),
		peID, planID)
	if err != nil {
		return nil, err
	}
	items, err := s.ListPlanExercises(planID)
	if err != nil {
		return nil, err
	}
	for i := range items {
		if items[i].ID == peID {
			return &items[i], nil
		}
	}
	return nil, nil
}

func (s *Store) RemovePlanExercise(planID, peID int64) error {
	_, err := s.db.Exec(`DELETE FROM plan_exercises WHERE id=? AND plan_id=?`, peID, planID)
	return err
}

func (s *Store) ReorderPlanExercises(planID int64, ids []int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for i, id := range ids {
		if _, err = tx.Exec(`UPDATE plan_exercises SET sort_order=? WHERE id=? AND plan_id=?`, i, id, planID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ── helpers ───────────────────────────────────────────────────────────────────

func nullableInt(v *int) interface{} {
	if v == nil {
		return nil
	}
	return *v
}

func nullableString(v *string) interface{} {
	if v == nil {
		return nil
	}
	return *v
}
