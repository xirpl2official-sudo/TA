package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"TA/api/siswa/database"
	"TA/api/siswa/utils"
)


// Register: siswa daftar akun (hanya untuk absen)
func Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		SendErrorResponse(w, http.StatusMethodNotAllowed, "Method tidak diizinkan")
		return
	}

	var input struct {
		NIS      string `json:"nis"`
		Password string `json:"password"`
		Email    string `json:"email"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		log.Printf("Error decode JSON: %v", err)
		SendErrorResponse(w, http.StatusBadRequest, "Format JSON tidak valid")
		return
	}

	log.Printf("Register request: NIS=%s, Email=%s", input.NIS, input.Email)

	if input.NIS == "" || input.Password == "" || input.Email == "" {
		SendErrorResponse(w, http.StatusBadRequest, "NIS, Password, dan Email wajib diisi")
		return
	}

	// Validasi email Google
	if !utils.IsGoogleAccount(input.Email) {
		SendErrorResponse(w, http.StatusBadRequest, "Email harus menggunakan domain Google (contoh: @gmail.com)")
		return
	}

	// 1. Cek apakah NIS ada di tabel siswa
	var dummy int
	err := database.DB.QueryRow("SELECT 1 FROM siswa WHERE nis = $1", input.NIS).Scan(&dummy)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Printf("NIS tidak ditemukan: %s", input.NIS)
			SendErrorResponse(w, http.StatusUnauthorized, "NIS tidak terdaftar sebagai siswa")
			return
		}
		log.Printf("Error cek NIS: %v", err)
		SendErrorResponse(w, http.StatusInternalServerError, "Gagal memverifikasi NIS")
		return
	}

	// 2. Cek apakah akun sudah terdaftar
	err = database.DB.QueryRow("SELECT 1 FROM akun_login_siswa WHERE nis = $1", input.NIS).Scan(&dummy)
	if err == nil {
		log.Printf("Akun sudah terdaftar: NIS=%s", input.NIS)
		SendErrorResponse(w, http.StatusConflict, "Akun untuk NIS ini sudah terdaftar")
		return
	} else if err != sql.ErrNoRows {
		log.Printf("Error cek akun existing: %v", err)
		SendErrorResponse(w, http.StatusInternalServerError, "Gagal memeriksa status akun")
		return
	}

	// 3. Insert ke akun_login_siswa (HANYA nis, password, email)
	// Password sebaiknya di-hash, tapi untuk demo kita simpan apa adanya dulu
	query := `INSERT INTO akun_login_siswa (nis, password, email) 
	          VALUES ($1, $2, $3) RETURNING created_at`
	var createdAt string
	err = database.DB.QueryRow(query, input.NIS, input.Password, input.Email).Scan(&createdAt)
	if err != nil {
		log.Printf("Error insert akun: %v", err)
		SendErrorResponse(w, http.StatusInternalServerError, "Gagal membuat akun")
		return
	}

	log.Printf("Akun berhasil dibuat: NIS=%s", input.NIS)

	// 4. Respons sukses
	responseData := map[string]interface{}{
		"nis":            input.NIS,
		"email":          input.Email,
		"created_at":     createdAt,
		"is_google_acct": utils.IsGoogleAccount(input.Email),
	}
	SendSuccessResponse(w, "Registrasi berhasil", responseData)
}

// Login: siswa login untuk absen
func Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		SendErrorResponse(w, http.StatusMethodNotAllowed, "Method tidak diizinkan")
		return
	}

	var input struct {
		NIS      string `json:"nis"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		log.Printf("Error decode JSON: %v", err)
		SendErrorResponse(w, http.StatusBadRequest, "Format JSON tidak valid")
		return
	}

	if input.NIS == "" || input.Password == "" {
		SendErrorResponse(w, http.StatusBadRequest, "NIS dan Password wajib diisi")
		return
	}

	// Ambil data akun + profil siswa dalam satu query
	query := `
		SELECT 
			s.nama_siswa, s.jk, s.jurusan, s.kelas,
			a.email, a.password
		FROM akun_login_siswa a
		JOIN siswa s ON a.nis = s.nis
		WHERE a.nis = $1
	`

	var namaSiswa, jk, jurusan, kelas, email, storedPassword string
	err := database.DB.QueryRow(query, input.NIS).Scan(
		&namaSiswa, &jk, &jurusan, &kelas, &email, &storedPassword,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			log.Printf("Akun tidak ditemukan: NIS=%s", input.NIS)
			SendErrorResponse(w, http.StatusUnauthorized, "NIS belum terdaftar atau belum membuat akun")
			return
		}
		log.Printf("Error query login: %v", err)
		SendErrorResponse(w, http.StatusInternalServerError, "Gagal memproses login")
		return
	}

	// Validasi password (sederhana: plaintext match)
	// ⚠️ Di produksi, gunakan bcrypt.CompareHashAndPassword!
	if input.Password != storedPassword {
		log.Printf("Password salah: NIS=%s", input.NIS)
		SendErrorResponse(w, http.StatusUnauthorized, "Password salah")
		return
	}

	log.Printf("Login berhasil: NIS=%s, Nama=%s", input.NIS, namaSiswa)

	responseData := map[string]interface{}{
		"nis":            input.NIS,
		"nama_siswa":     namaSiswa,
		"jk":             jk,
		"jurusan":        jurusan,
		"kelas":          kelas,
		"email":          email,
		"is_google_acct": utils.IsGoogleAccount(email),
	}
	SendSuccessResponse(w, "Login berhasil", responseData)
}