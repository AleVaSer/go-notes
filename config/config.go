package config

import "os"

var JwtSecret = []byte(os.Getenv("JWT_SECRET"))

type contextKey string

const UserIDKey contextKey = "user_id"
