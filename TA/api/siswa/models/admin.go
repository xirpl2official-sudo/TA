package models

type Admin struct {
	IDAdmin   int    `json:"id_admin"`
	IDStaff   int    `json:"id_staff"`
	NamaAdmin string `json:"nama_admin"`
}