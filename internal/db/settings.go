package db

import "physio/internal/models"

func (s *Store) GetSettings() (models.Settings, error) {
	rows, err := s.db.Query(`SELECT key, value FROM settings`)
	if err != nil {
		return models.Settings{}, err
	}
	defer rows.Close()

	settings := models.Settings{AIProvider: "anthropic"}
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return settings, err
		}
		switch k {
		case "ai_provider":
			settings.AIProvider = v
		case "anthropic_api_key":
			settings.AnthropicAPIKey = v
		case "gemini_api_key":
			settings.GeminiAPIKey = v
		case "model":
			settings.Model = v
		}
	}
	return settings, nil
}

func (s *Store) UpdateSettings(settings models.Settings) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	upsert := `INSERT INTO settings (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`
	if _, err := tx.Exec(upsert, "ai_provider", settings.AIProvider); err != nil {
		return err
	}
	if _, err := tx.Exec(upsert, "anthropic_api_key", settings.AnthropicAPIKey); err != nil {
		return err
	}
	if _, err := tx.Exec(upsert, "gemini_api_key", settings.GeminiAPIKey); err != nil {
		return err
	}
	if _, err := tx.Exec(upsert, "model", settings.Model); err != nil {
		return err
	}
	return tx.Commit()
}
