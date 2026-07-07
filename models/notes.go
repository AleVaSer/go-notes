package models

type Note struct {
	ID     int    `json:"id"`
	UserId int    `json:"user_id"`
	Text   string `json:"text"`
}

type CreateNote struct {
	Text string `json:"text"`
}
