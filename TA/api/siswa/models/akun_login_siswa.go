package models

type AkunLoginSiswa struct {
	NIS        string `json:"nis"`
	Password   string `json:"password"`
	Email      string `json:"email"`
	CreatedAt  string `json:"created_at"`
}