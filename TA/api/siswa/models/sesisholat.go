package models

type SesiSholat struct {
	IDSholat     int    `json:"id_sholat"`
	NamaSholat   string `json:"nama_sholat"`
	WaktuMulai   string `json:"waktu_mulai"`
	WaktuSelesai string `json:"waktu_selesai"`
	Tanggal      string `json:"tanggal"`
}

