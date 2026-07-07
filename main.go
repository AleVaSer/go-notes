package main

import (
	"context"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"go-notes/handlers"
	jwt "go-notes/middleware"
	"log"
	"net/http"
	"os"
)

func main() {
	godotenv.Load()
	if err := godotenv.Load(); err != nil {
		log.Fatal("ошибка загрузки .env")
	}
	pool, err := pgxpool.New(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal("не удалось подключиться:", err)
	}
	defer pool.Close()
	h := &handlers.DBHandler{Pool: pool}
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Group(func(r chi.Router) {
		r.Use(jwt.CheckToken)
		r.Get("/notes", h.GetNotes)
		r.Post("/notes", h.CreateNotes)
		r.Delete("/notes/{id}", h.DeleteNotes)
	})

	r.Post("/register", h.Register)
	r.Post("/auth", h.Login)
	http.ListenAndServe(":8080", r)
}
