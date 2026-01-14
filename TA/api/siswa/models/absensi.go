package models

type Absensi struct {
	IDAbsen   int    `json:"id_absen"`
	NIS       string `json:"nis"`
	IDJadwal  int    `json:"id_jadwal"`
	Tanggal   string `json:"tanggal"`
	Status    string `json:"status"` // hadir, izin, sakit, alfa
	Deskripsi string `json:"deskripsi"`
	CreatedAt string `json:"created_at"`
}