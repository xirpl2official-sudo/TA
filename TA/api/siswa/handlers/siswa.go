package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"
	"TA/api/siswa/database"
	"TA/api/siswa/models"
)

// GetSiswa: Ambil semua data siswa
func GetSiswa(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		SendErrorResponse(w, http.StatusMethodNotAllowed, "Method tidak diizinkan")
		return
	}

	rows, err := database.DB.Query("SELECT nis, nama_siswa, jk, jurusan, kelas FROM siswa")
	if err != nil {
		SendErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	var siswaList []models.Siswa
	for rows.Next() {
		var s models.Siswa
		err := rows.Scan(&s.NIS, &s.NamaSiswa, &s.JenisKelamin, &s.Jurusan, &s.Kelas)
		if err != nil {
			SendErrorResponse(w, http.StatusInternalServerError, err.Error())
			return
		}
		siswaList = append(siswaList, s)
	}

	SendSuccessResponse(w, "Data siswa berhasil diambil", siswaList)
}

// GetSiswaByID: Ambil data siswa berdasarkan NIS
func GetSiswaByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		SendErrorResponse(w, http.StatusMethodNotAllowed, "Method tidak diizinkan")
		return
	}

	nis := strings.TrimPrefix(r.URL.Path, "/api/siswa/")
	if nis == "" {
		SendErrorResponse(w, http.StatusBadRequest, "NIS tidak valid")
		return
	}

	var s models.Siswa
	err := database.DB.QueryRow("SELECT nis, nama_siswa, jk, jurusan, kelas FROM siswa WHERE nis = $1", nis).
		Scan(&s.NIS, &s.NamaSiswa, &s.JenisKelamin, &s.Jurusan, &s.Kelas)
	if err != nil {
		if err == sql.ErrNoRows {
			SendErrorResponse(w, http.StatusNotFound, "Siswa tidak ditemukan")
		} else {
			SendErrorResponse(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	SendSuccessResponse(w, "Data siswa berhasil diambil", s)
}

// CreateSiswa: Tambah data siswa baru
func CreateSiswa(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		SendErrorResponse(w, http.StatusMethodNotAllowed, "Method tidak diizinkan")
		return
	}

	var s models.Siswa
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		SendErrorResponse(w, http.StatusBadRequest, "Format JSON tidak valid")
		return
	}

	query := `INSERT INTO siswa (nis, nama_siswa, jk, jurusan, kelas) 
	          VALUES ($1, $2, $3, $4, $5) RETURNING nis`
	err := database.DB.QueryRow(query, s.NIS, s.NamaSiswa, s.JenisKelamin, s.Jurusan, s.Kelas).Scan(&s.NIS)
	if err != nil {
		SendErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	SendSuccessResponse(w, "Siswa berhasil ditambahkan", s)
}

// UpdateSiswa: Ubah data siswa (kelas, jurusan, dll)
func UpdateSiswa(w http.ResponseWriter, r *http.Request) {
	if r.Method != "PUT" {
		SendErrorResponse(w, http.StatusMethodNotAllowed, "Method tidak diizinkan")
		return
	}

	nis := strings.TrimPrefix(r.URL.Path, "/api/siswa/")
	if nis == "" {
		SendErrorResponse(w, http.StatusBadRequest, "NIS tidak valid")
		return
	}

	var s models.Siswa
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		SendErrorResponse(w, http.StatusBadRequest, "Format JSON tidak valid")
		return
	}

	query := `UPDATE siswa SET nama_siswa = $1, jk = $2, jurusan = $3, kelas = $4
	          WHERE nis = $5`
	result, err := database.DB.Exec(query, s.NamaSiswa, s.JenisKelamin, s.Jurusan, s.Kelas, nis)
	if err != nil {
		SendErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		SendErrorResponse(w, http.StatusNotFound, "Siswa tidak ditemukan")
		return
	}

	s.NIS = nis
	SendSuccessResponse(w, "Siswa berhasil diperbarui", s)
}

// DeleteSiswa: Hapus data siswa
func DeleteSiswa(w http.ResponseWriter, r *http.Request) {
	if r.Method != "DELETE" {
		SendErrorResponse(w, http.StatusMethodNotAllowed, "Method tidak diizinkan")
		return
	}

	nis := strings.TrimPrefix(r.URL.Path, "/api/siswa/")
	if nis == "" {
		SendErrorResponse(w, http.StatusBadRequest, "NIS tidak valid")
		return
	}

	result, err := database.DB.Exec("DELETE FROM siswa WHERE nis = $1", nis)
	if err != nil {
		SendErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		SendErrorResponse(w, http.StatusNotFound, "Siswa tidak ditemukan")
		return
	}

	SendSuccessResponse(w, "Siswa berhasil dihapus", nil)
}