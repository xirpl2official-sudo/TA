package models

type JadwalSholat struct {
	IDJadwal    int    `json:"id_jadwal"`
	Hari        string `json:"hari"`
	JenisSholat string `json:"jenis_sholat"`
	WaktuMulai  string `json:"waktu_mulai"`
	WaktuSelesai string `json:"waktu_selesai"`
	Jurusan     string `json:"jurusan"` // NULL jika umum
	CreatedAt   string `json:"created_at"`
}