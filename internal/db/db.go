package db

import (
	"database/sql"
	"fmt"
	"physio/internal/models"
	"strings"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

func New(dsn string) (*Store, error) {
	db, err := sql.Open("sqlite", dsn+"?_foreign_keys=on")
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	db.SetMaxOpenConns(1)
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping db: %w", err)
	}
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return s, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) migrate() error {
	if _, err := s.db.Exec(schema); err != nil {
		return err
	}
	// Additive column migrations — safe to ignore if column already exists.
	s.db.Exec(`ALTER TABLE plan_exercises ADD COLUMN times_per_day INTEGER NOT NULL DEFAULT 1`)     //nolint:errcheck
	s.db.Exec(`ALTER TABLE exercises ADD COLUMN title_nl TEXT NOT NULL DEFAULT ''`)                  //nolint:errcheck
	s.db.Exec(`ALTER TABLE exercises ADD COLUMN description_nl TEXT NOT NULL DEFAULT ''`)            //nolint:errcheck
	s.db.Exec(`ALTER TABLE exercises ADD COLUMN notes_nl TEXT NOT NULL DEFAULT ''`)                  //nolint:errcheck
	s.db.Exec(`ALTER TABLE instructions ADD COLUMN text_nl TEXT NOT NULL DEFAULT ''`)                //nolint:errcheck
	if err := s.seedSampleData(); err != nil {
		return err
	}
	if _, err := s.db.Exec(seedGeriatric); err != nil {
		return err
	}
	if _, err := s.db.Exec(seedGeriatric2); err != nil {
		return err
	}
	if _, err := s.db.Exec(seedImages); err != nil {
		return err
	}
	_, err := s.db.Exec(seedTranslations)
	return err
}

func (s *Store) seedSampleData() error {
	var count int
	s.db.QueryRow(`SELECT COUNT(*) FROM exercises`).Scan(&count) //nolint:errcheck
	if count > 0 {
		return nil
	}
	_, err := s.db.Exec(seedExercises)
	return err
}

// ── Pathologies ───────────────────────────────────────────────────────────────

func (s *Store) ListPathologies() ([]models.Pathology, error) {
	rows, err := s.db.Query(`
		SELECT p.id, p.name, p.description, p.body_region, p.sort_order,
		       COUNT(ep.exercise_id) as exercise_count
		FROM pathologies p
		LEFT JOIN exercise_pathologies ep ON p.id = ep.pathology_id
		GROUP BY p.id
		ORDER BY p.sort_order ASC, p.id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pathologies []models.Pathology
	for rows.Next() {
		var p models.Pathology
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.BodyRegion, &p.SortOrder, &p.ExerciseCount); err != nil {
			return nil, err
		}
		pathologies = append(pathologies, p)
	}
	return pathologies, rows.Err()
}

func (s *Store) GetPathology(id int64) (*models.Pathology, error) {
	p := &models.Pathology{}
	err := s.db.QueryRow(`
		SELECT id, name, description, body_region, sort_order
		FROM pathologies WHERE id = ?`, id).Scan(
		&p.ID, &p.Name, &p.Description, &p.BodyRegion, &p.SortOrder)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return p, err
}

func (s *Store) CreatePathology(req models.CreatePathologyRequest) (*models.Pathology, error) {
	if req.BodyRegion == "" {
		req.BodyRegion = "general"
	}
	res, err := s.db.Exec(`
		INSERT INTO pathologies (name, description, body_region) VALUES (?, ?, ?)`,
		req.Name, req.Description, req.BodyRegion)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return s.GetPathology(id)
}

func (s *Store) UpdatePathology(id int64, req models.CreatePathologyRequest) (*models.Pathology, error) {
	_, err := s.db.Exec(`
		UPDATE pathologies SET name=?, description=?, body_region=? WHERE id=?`,
		req.Name, req.Description, req.BodyRegion, id)
	if err != nil {
		return nil, err
	}
	return s.GetPathology(id)
}

func (s *Store) DeletePathology(id int64) error {
	_, err := s.db.Exec(`DELETE FROM pathologies WHERE id=?`, id)
	return err
}

// ── Exercises ─────────────────────────────────────────────────────────────────

func (s *Store) ListExercises(f models.ExerciseFilter) ([]models.Exercise, error) {
	query := `
		SELECT DISTINCT e.id, e.title, e.title_nl, e.description, e.description_nl, e.image_url,
		       e.sets, e.reps, e.duration_sec, e.rest_sec,
		       e.difficulty, e.phase, e.notes, e.notes_nl, e.favorited,
		       e.sort_order, e.created_at, e.updated_at
		FROM exercises e`

	var args []interface{}
	var where []string

	if f.Pathology != "" {
		query += `
		JOIN exercise_pathologies ep ON e.id = ep.exercise_id
		JOIN pathologies p ON ep.pathology_id = p.id`
		where = append(where, "LOWER(p.name) = LOWER(?)")
		args = append(args, f.Pathology)
	}

	if f.Phase != "" {
		where = append(where, "e.phase = ?")
		args = append(args, f.Phase)
	}
	if f.Difficulty != "" {
		where = append(where, "e.difficulty = ?")
		args = append(args, f.Difficulty)
	}
	if f.Query != "" {
		where = append(where, "(LOWER(e.title) LIKE LOWER(?) OR LOWER(e.description) LIKE LOWER(?))")
		q := "%" + f.Query + "%"
		args = append(args, q, q)
	}

	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}
	query += " ORDER BY e.sort_order ASC, e.id DESC"

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var exercises []models.Exercise
	for rows.Next() {
		var e models.Exercise
		if err := rows.Scan(&e.ID, &e.Title, &e.TitleNL, &e.Description, &e.DescriptionNL, &e.ImageURL,
			&e.Sets, &e.Reps, &e.DurationSec, &e.RestSec,
			&e.Difficulty, &e.Phase, &e.Notes, &e.NotesNL, &e.Favorited,
			&e.SortOrder, &e.CreatedAt, &e.UpdatedAt); err != nil {
			return nil, err
		}
		exercises = append(exercises, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()

	for i := range exercises {
		exercises[i].Pathologies, _ = s.GetExercisePathologies(exercises[i].ID)
	}
	return exercises, nil
}

func (s *Store) GetExercise(id int64) (*models.Exercise, error) {
	e := &models.Exercise{}
	err := s.db.QueryRow(`
		SELECT id, title, title_nl, description, description_nl, image_url,
		       sets, reps, duration_sec, rest_sec,
		       difficulty, phase, notes, notes_nl, favorited,
		       sort_order, created_at, updated_at
		FROM exercises WHERE id = ?`, id).Scan(
		&e.ID, &e.Title, &e.TitleNL, &e.Description, &e.DescriptionNL, &e.ImageURL,
		&e.Sets, &e.Reps, &e.DurationSec, &e.RestSec,
		&e.Difficulty, &e.Phase, &e.Notes, &e.NotesNL, &e.Favorited,
		&e.SortOrder, &e.CreatedAt, &e.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var ierr error
	e.Instructions, ierr = s.GetInstructions(id)
	if ierr != nil {
		return nil, ierr
	}
	e.Pathologies, _ = s.GetExercisePathologies(id)
	return e, nil
}

func (s *Store) CreateExercise(req models.CreateExerciseRequest) (*models.Exercise, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if req.Sets == 0 {
		req.Sets = 3
	}
	if req.Reps == 0 && req.DurationSec == 0 {
		req.Reps = 10
	}
	if req.Difficulty == "" {
		req.Difficulty = "medium"
	}
	if req.Phase == "" {
		req.Phase = "functional"
	}

	res, err := tx.Exec(`
		INSERT INTO exercises (title, title_nl, description, description_nl, image_url, sets, reps, duration_sec, rest_sec, difficulty, phase, notes, notes_nl)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		req.Title, req.TitleNL, req.Description, req.DescriptionNL, req.ImageURL,
		req.Sets, req.Reps, req.DurationSec, req.RestSec,
		req.Difficulty, req.Phase, req.Notes, req.NotesNL)
	if err != nil {
		return nil, err
	}
	exerciseID, _ := res.LastInsertId()

	for i, inst := range req.Instructions {
		if inst.StepNumber == 0 {
			inst.StepNumber = i + 1
		}
		_, err = tx.Exec(`INSERT INTO instructions (exercise_id, step_number, text, text_nl) VALUES (?, ?, ?, ?)`,
			exerciseID, inst.StepNumber, inst.Text, inst.TextNL)
		if err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	// Add pathologies outside transaction
	for _, pName := range req.Pathologies {
		_ = s.AddExercisePathology(exerciseID, pName)
	}

	return s.GetExercise(exerciseID)
}

func (s *Store) UpdateExercise(id int64, req models.CreateExerciseRequest) (*models.Exercise, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	_, err = tx.Exec(`
		UPDATE exercises SET
		    title=?, title_nl=?, description=?, description_nl=?, image_url=?,
		    sets=?, reps=?, duration_sec=?, rest_sec=?,
		    difficulty=?, phase=?, notes=?, notes_nl=?,
		    updated_at=CURRENT_TIMESTAMP
		WHERE id=?`,
		req.Title, req.TitleNL, req.Description, req.DescriptionNL, req.ImageURL,
		req.Sets, req.Reps, req.DurationSec, req.RestSec,
		req.Difficulty, req.Phase, req.Notes, req.NotesNL, id)
	if err != nil {
		return nil, err
	}

	tx.Exec(`DELETE FROM instructions WHERE exercise_id=?`, id)

	for i, inst := range req.Instructions {
		if inst.StepNumber == 0 {
			inst.StepNumber = i + 1
		}
		_, err = tx.Exec(`INSERT INTO instructions (exercise_id, step_number, text, text_nl) VALUES (?, ?, ?, ?)`,
			id, inst.StepNumber, inst.Text, inst.TextNL)
		if err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	// Sync pathologies
	s.db.Exec(`DELETE FROM exercise_pathologies WHERE exercise_id=?`, id)
	for _, pName := range req.Pathologies {
		_ = s.AddExercisePathology(id, pName)
	}

	return s.GetExercise(id)
}

var patchAllowlist = map[string]bool{
	"title": true, "title_nl": true,
	"description": true, "description_nl": true,
	"image_url": true,
	"sets": true, "reps": true, "duration_sec": true, "rest_sec": true,
	"difficulty": true, "phase": true,
	"notes": true, "notes_nl": true,
	"favorited": true,
}

func (s *Store) PatchExercise(id int64, field string, value interface{}) error {
	if !patchAllowlist[field] {
		return fmt.Errorf("field %q not patchable", field)
	}
	_, err := s.db.Exec(
		fmt.Sprintf(`UPDATE exercises SET %s=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`, field),
		value, id)
	return err
}

func (s *Store) DeleteExercise(id int64) error {
	_, err := s.db.Exec(`DELETE FROM exercises WHERE id=?`, id)
	return err
}

func (s *Store) ReorderExercises(ids []int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for i, id := range ids {
		if _, err = tx.Exec(`UPDATE exercises SET sort_order=? WHERE id=?`, i, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ── Instructions ──────────────────────────────────────────────────────────────

func (s *Store) GetInstructions(exerciseID int64) ([]models.Instruction, error) {
	rows, err := s.db.Query(`
		SELECT id, exercise_id, step_number, text, text_nl
		FROM instructions WHERE exercise_id=? ORDER BY step_number`, exerciseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var insts []models.Instruction
	for rows.Next() {
		var inst models.Instruction
		if err := rows.Scan(&inst.ID, &inst.ExerciseID, &inst.StepNumber, &inst.Text, &inst.TextNL); err != nil {
			return nil, err
		}
		insts = append(insts, inst)
	}
	return insts, rows.Err()
}

func (s *Store) AddInstruction(exerciseID int64, inp models.InstructionInput) (*models.Instruction, error) {
	res, err := s.db.Exec(`
		INSERT INTO instructions (exercise_id, step_number, text, text_nl) VALUES (?, ?, ?, ?)`,
		exerciseID, inp.StepNumber, inp.Text, inp.TextNL)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &models.Instruction{ID: id, ExerciseID: exerciseID, StepNumber: inp.StepNumber, Text: inp.Text, TextNL: inp.TextNL}, nil
}

func (s *Store) UpdateInstruction(id, exerciseID int64, inp models.InstructionInput) (*models.Instruction, error) {
	_, err := s.db.Exec(`
		UPDATE instructions SET step_number=?, text=?, text_nl=? WHERE id=? AND exercise_id=?`,
		inp.StepNumber, inp.Text, inp.TextNL, id, exerciseID)
	if err != nil {
		return nil, err
	}
	return &models.Instruction{ID: id, ExerciseID: exerciseID, StepNumber: inp.StepNumber, Text: inp.Text, TextNL: inp.TextNL}, nil
}

func (s *Store) DeleteInstruction(id, exerciseID int64) error {
	_, err := s.db.Exec(`DELETE FROM instructions WHERE id=? AND exercise_id=?`, id, exerciseID)
	return err
}

// ── Exercise Pathologies ──────────────────────────────────────────────────────

func (s *Store) GetExercisePathologies(exerciseID int64) ([]string, error) {
	rows, err := s.db.Query(`
		SELECT p.name FROM pathologies p
		JOIN exercise_pathologies ep ON p.id = ep.pathology_id
		WHERE ep.exercise_id = ?
		ORDER BY p.name`, exerciseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	return names, rows.Err()
}

func (s *Store) AddExercisePathology(exerciseID int64, pathologyName string) error {
	pathologyName = strings.TrimSpace(pathologyName)
	if pathologyName == "" {
		return nil
	}
	var pathologyID int64
	err := s.db.QueryRow(`SELECT id FROM pathologies WHERE LOWER(name) = LOWER(?)`, pathologyName).Scan(&pathologyID)
	if err == sql.ErrNoRows {
		return fmt.Errorf("pathology %q not found", pathologyName)
	}
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`INSERT OR IGNORE INTO exercise_pathologies (exercise_id, pathology_id) VALUES (?, ?)`,
		exerciseID, pathologyID)
	return err
}

func (s *Store) RemoveExercisePathology(exerciseID int64, pathologyName string) error {
	_, err := s.db.Exec(`
		DELETE FROM exercise_pathologies
		WHERE exercise_id = ? AND pathology_id = (SELECT id FROM pathologies WHERE LOWER(name) = LOWER(?))`,
		exerciseID, pathologyName)
	return err
}
