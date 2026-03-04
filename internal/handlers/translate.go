package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"

	"physio/internal/models"
)

// TranslateExercise calls the AI provider to translate exercise fields.
// POST /api/exercises/{id}/translate
func (h *Handler) TranslateExercise(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid exercise id")
		return
	}

	var req models.TranslateRequest
	if err := h.decodeJSON(r, &req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if req.Direction != "en_to_nl" && req.Direction != "nl_to_en" {
		h.writeError(w, http.StatusBadRequest, "direction must be en_to_nl or nl_to_en")
		return
	}

	exercise, err := h.Store.GetExercise(id)
	if err != nil || exercise == nil {
		h.writeError(w, http.StatusNotFound, "exercise not found")
		return
	}

	settings, _ := h.Store.GetSettings()

	// Build source payload depending on direction
	type instrSrc struct {
		ID   int64  `json:"id"`
		Text string `json:"text"`
	}
	type sourcePayload struct {
		Title        string     `json:"title"`
		Description  string     `json:"description"`
		Notes        string     `json:"notes"`
		Instructions []instrSrc `json:"instructions"`
	}

	var src sourcePayload
	if req.Direction == "en_to_nl" {
		src.Title = exercise.Title
		src.Description = exercise.Description
		src.Notes = exercise.Notes
		for _, inst := range exercise.Instructions {
			src.Instructions = append(src.Instructions, instrSrc{ID: inst.ID, Text: inst.Text})
		}
	} else {
		src.Title = exercise.TitleNL
		src.Description = exercise.DescriptionNL
		src.Notes = exercise.NotesNL
		for _, inst := range exercise.Instructions {
			src.Instructions = append(src.Instructions, instrSrc{ID: inst.ID, Text: inst.TextNL})
		}
	}

	srcJSON, _ := json.Marshal(src)

	var targetLang string
	if req.Direction == "en_to_nl" {
		targetLang = "Dutch (Nederlands)"
	} else {
		targetLang = "English"
	}

	systemPrompt := fmt.Sprintf(
		"You are a professional physiotherapy translator. Translate the provided exercise content into %s. "+
			"Return ONLY valid JSON with the same structure as the input, replacing each text field with its translation. "+
			"Do not add, remove, or reorder fields. Preserve all instruction IDs exactly. "+
			"Use professional physiotherapy terminology appropriate for clinicians.",
		targetLang,
	)
	userPrompt := fmt.Sprintf(
		"Translate this physiotherapy exercise content to %s:\n%s\n\n"+
			"Return JSON with fields: title, description, notes, instructions (array of {id, text}).",
		targetLang, string(srcJSON),
	)

	var translated []byte
	if settings.AIProvider == "gemini" {
		apiKey := settings.GeminiAPIKey
		if apiKey == "" {
			apiKey = os.Getenv("GEMINI_API_KEY")
		}
		if apiKey == "" {
			h.writeError(w, http.StatusServiceUnavailable, "Translation service not configured: GEMINI_API_KEY missing")
			return
		}
		model := settings.Model
		if model == "" {
			model = "gemini-2.5-flash"
		}
		translated, err = translateGemini(apiKey, model, systemPrompt, userPrompt)
	} else {
		apiKey := settings.AnthropicAPIKey
		if apiKey == "" {
			apiKey = os.Getenv("ANTHROPIC_API_KEY")
		}
		if apiKey == "" {
			h.writeError(w, http.StatusServiceUnavailable, "Translation service not configured: ANTHROPIC_API_KEY missing")
			return
		}
		model := settings.Model
		if model == "" {
			model = "claude-haiku-4-5-20251001"
		}
		translated, err = translateAnthropic(apiKey, model, systemPrompt, userPrompt)
	}
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Parse the AI response
	var result struct {
		Title        string `json:"title"`
		Description  string `json:"description"`
		Notes        string `json:"notes"`
		Instructions []struct {
			ID   int64  `json:"id"`
			Text string `json:"text"`
		} `json:"instructions"`
	}

	raw := string(translated)
	start := strings.Index(raw, "{")
	end := strings.LastIndex(raw, "}")
	if start >= 0 && end > start {
		raw = raw[start : end+1]
	}
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		h.writeError(w, http.StatusInternalServerError, "failed to parse AI response")
		return
	}

	// Build response in direction-appropriate fields
	resp := models.SaveTranslationsRequest{Direction: req.Direction}
	if req.Direction == "en_to_nl" {
		resp.TitleNL = result.Title
		resp.DescriptionNL = result.Description
		resp.NotesNL = result.Notes
		for _, inst := range result.Instructions {
			resp.Instructions = append(resp.Instructions, models.TranslationInstruction{
				ID:     inst.ID,
				TextNL: inst.Text,
			})
		}
	} else {
		resp.Title = result.Title
		resp.Description = result.Description
		resp.Notes = result.Notes
		for _, inst := range result.Instructions {
			resp.Instructions = append(resp.Instructions, models.TranslationInstruction{
				ID:   inst.ID,
				Text: inst.Text,
			})
		}
	}

	h.writeJSON(w, http.StatusOK, resp)
}

// SaveTranslations saves approved translation fields.
// PUT /api/exercises/{id}/translations
func (h *Handler) SaveTranslations(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid exercise id")
		return
	}

	var req models.SaveTranslationsRequest
	if err := h.decodeJSON(r, &req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if req.Direction != "en_to_nl" && req.Direction != "nl_to_en" {
		h.writeError(w, http.StatusBadRequest, "direction must be en_to_nl or nl_to_en")
		return
	}

	if err := h.Store.SaveTranslations(id, req); err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	exercise, err := h.Store.GetExercise(id)
	if err != nil || exercise == nil {
		h.writeError(w, http.StatusNotFound, "exercise not found after save")
		return
	}
	h.writeJSON(w, http.StatusOK, exercise)
}

func translateAnthropic(apiKey, model, system, user string) ([]byte, error) {
	body, _ := json.Marshal(map[string]interface{}{
		"model":      model,
		"max_tokens": 2048,
		"system":     system,
		"messages":   []map[string]string{{"role": "user", "content": user}},
	})

	req, _ := http.NewRequest("POST", "https://api.anthropic.com/v1/messages", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		Content []struct{ Text string `json:"text"` } `json:"content"`
		Error   struct{ Message string `json:"message"` } `json:"error"`
	}
	json.NewDecoder(resp.Body).Decode(&result)
	if resp.StatusCode != http.StatusOK {
		msg := result.Error.Message
		if msg == "" {
			msg = fmt.Sprintf("Anthropic API error %d", resp.StatusCode)
		}
		return nil, fmt.Errorf("Anthropic: %s", msg)
	}
	if len(result.Content) == 0 {
		return nil, fmt.Errorf("no response from Anthropic")
	}
	return []byte(result.Content[0].Text), nil
}

func translateGemini(apiKey, model, system, user string) ([]byte, error) {
	url := "https://generativelanguage.googleapis.com/v1beta/models/" + model + ":generateContent?key=" + apiKey
	body, _ := json.Marshal(map[string]interface{}{
		"system_instruction": map[string]interface{}{
			"parts": []map[string]string{{"text": system}},
		},
		"contents": []map[string]interface{}{
			{"parts": []map[string]string{{"text": user}}},
		},
		"generationConfig": map[string]interface{}{
			"response_mime_type": "application/json",
		},
	})

	resp, err := http.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
		Error struct{ Message string `json:"message"` } `json:"error"`
	}
	json.NewDecoder(resp.Body).Decode(&result)
	if resp.StatusCode != http.StatusOK {
		msg := result.Error.Message
		if msg == "" {
			msg = fmt.Sprintf("Gemini API error %d", resp.StatusCode)
		}
		return nil, fmt.Errorf("Gemini: %s", msg)
	}
	if len(result.Candidates) == 0 {
		return nil, fmt.Errorf("no response from Gemini")
	}
	return []byte(result.Candidates[0].Content.Parts[0].Text), nil
}
