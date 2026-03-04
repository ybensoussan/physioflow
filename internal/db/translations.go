package db

import "physio/internal/models"

func (s *Store) SaveTranslations(id int64, req models.SaveTranslationsRequest) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if req.Direction == "en_to_nl" {
		_, err = tx.Exec(`
			UPDATE exercises SET title_nl=?, description_nl=?, notes_nl=?, updated_at=CURRENT_TIMESTAMP
			WHERE id=?`, req.TitleNL, req.DescriptionNL, req.NotesNL, id)
		if err != nil {
			return err
		}
		for _, inst := range req.Instructions {
			_, err = tx.Exec(`UPDATE instructions SET text_nl=? WHERE id=? AND exercise_id=?`,
				inst.TextNL, inst.ID, id)
			if err != nil {
				return err
			}
		}
	} else {
		_, err = tx.Exec(`
			UPDATE exercises SET title=?, description=?, notes=?, updated_at=CURRENT_TIMESTAMP
			WHERE id=?`, req.Title, req.Description, req.Notes, id)
		if err != nil {
			return err
		}
		for _, inst := range req.Instructions {
			_, err = tx.Exec(`UPDATE instructions SET text=? WHERE id=? AND exercise_id=?`,
				inst.Text, inst.ID, id)
			if err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}
