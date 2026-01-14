package models

type Siswa struct {
	NIS            string `json:"nis"`
	NamaSiswa      string `json:"nama_siswa"`
	JenisKelamin   string `json:"jk"`
	Jurusan        string `json:"jurusan"`
	Kelas          string `json:"kelas"`
}