package models

type Guru struct {
	IDGuru    int    `json:"id_guru"`
	IDStaff   int    `json:"id_staff"`
	NIP       string `json:"nip"`
	NamaGuru  string `json:"nama_guru"`
	KelasWali string `json:"kelas_wali"` // NULL jika guru biasa
}