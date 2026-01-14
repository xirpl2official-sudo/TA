package routes

import (
	"net/http"
	"strings"
	"TA/api/siswa/handlers"
	"TA/api/siswa/middleware"
)

func SetupRoutes(w http.ResponseWriter, r *http.Request) {
	// Routing untuk siswa
	if strings.HasPrefix(r.URL.Path, "/api/siswa") {
		SiswaRoutes(w, r)
		return
	}

	// Routing untuk akun login (registrasi & login)
	switch r.URL.Path {
	case "/api/register":
		handlers.Register(w, r)
	case "/api/login":
		handlers.Login(w, r)
	case "/api/status":
		handlers.SendSuccessResponse(w, "API berjalan", nil)
	default:
		handlers.SendErrorResponse(w, http.StatusNotFound, "Endpoint tidak ditemukan")
	}
}

func SiswaRoutes(w http.ResponseWriter, r *http.Request) {
	// Terapkan middleware CORS ke rute siswa
	next := func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/siswa":
			switch r.Method {
			case "GET":
				handlers.GetSiswa(w, r)
			case "POST":
				handlers.CreateSiswa(w, r)
			default:
				handlers.SendErrorResponse(w, http.StatusMethodNotAllowed, "Method tidak diizinkan")
			}
		default:
			// Rute dengan ID siswa
			idStr := strings.TrimPrefix(r.URL.Path, "/api/siswa/")
			if idStr == "" {
				handlers.SendErrorResponse(w, http.StatusNotFound, "ID tidak ditemukan")
				return
			}

			switch r.Method {
			case "GET":
				handlers.GetSiswaByID(w, r)
			case "PUT":
				handlers.UpdateSiswa(w, r)
			case "DELETE":
				handlers.DeleteSiswa(w, r)
			default:
				handlers.SendErrorResponse(w, http.StatusMethodNotAllowed, "Method tidak diizinkan")
			}
		}
	}
	
	middleware.EnableCORS(next)(w, r)
}