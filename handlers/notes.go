package handlers

import (
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"go-notes/config"
	"go-notes/models"
	"net/http"
	"strconv"
)

func (h *DBHandler) GetNotes(w http.ResponseWriter, r *http.Request) {
	userId := r.Context().Value(config.UserIDKey).(int)
	notes, err := h.Pool.Query(r.Context(), "SELECT id, user_id, text FROM notes WHERE user_id = $1", userId)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	var notesList []models.Note

	for notes.Next() {
		var n models.Note
		notes.Scan(&n.ID, &n.UserId, &n.Text)
		notesList = append(notesList, n)
	}

	writeJSON(w, http.StatusOK, notesList)
}

func (h *DBHandler) CreateNotes(w http.ResponseWriter, r *http.Request) {
	var req models.CreateNote
	userId := r.Context().Value(config.UserIDKey).(int)

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		return
	}
	command, err := h.Pool.Exec(r.Context(), "INSERT INTO notes (user_id, text) VALUES ($1, $2)", userId, req.Text)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, "Note created")
}

func (h *DBHandler) DeleteNotes(w http.ResponseWriter, r *http.Request) {
	userId := r.Context().Value(config.UserIDKey).(int)
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))

	_, err := h.Pool.Exec(r.Context(), "DELETE FROM notes WHERE id = $1 AND user_id = $2", id, userId)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, "Deleted note successfully")
}
