package models

type UsersStaff struct {
	ID       int    `json:"id_staff"`
	Username string `json:"username"`
	Password string `json:"password"`
	Role     string `json:"role"` // admin, guru, walikelas
	CreatedAt string `json:"created_at"`
}