package handlers

import (
	"encoding/json"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go-notes/config"
	"go-notes/models"
	"golang.org/x/crypto/bcrypt"
	"log"
	"net/http"
	"strconv"
	"time"
)

type DBHandler struct {
	Pool *pgxpool.Pool
}

func (h *DBHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req models.CreateUser
	var id int

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		return
	}

	hashPass, _ := bcrypt.GenerateFromPassword([]byte(req.Pass), bcrypt.DefaultCost)
	log.Println(req.Email, string(hashPass))
	err := h.Pool.QueryRow(r.Context(), "INSERT INTO users (email, password_hash) Values ($1, $2) RETURNING id", req.Email, hashPass).Scan(&id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]string{"ID": strconv.Itoa(id)})
}

func (h *DBHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.CreateUser
	var id int
	var passwordHash string

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		return
	}

	err := h.Pool.QueryRow(r.Context(), "SELECT id, password_hash FROM users WHERE email = $1", req.Email).Scan(&id, &passwordHash)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": err.Error()})
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(req.Pass))
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": err.Error()})
		return
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": id,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	})

	tokenString, err := token.SignedString(config.JwtSecret)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	writeJSON(w, http.StatusOK, map[string]string{"token": tokenString})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
