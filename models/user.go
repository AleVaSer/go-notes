package models

type User struct {
	ID           int    `json:"id"`
	Email        string `json:"email"`
	PasswordHash string `json:"-"`
}
type CreateUser struct {
	Email string `json:"email"`
	Pass  string `json:"pass"`
}
