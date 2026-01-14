package main

import (
	"log"
	"net/http"
	"TA/api/siswa/database"
	"TA/api/siswa/routes"
	"TA/api/siswa/middleware"
)

func main() {
	database.InitDB()
	defer database.CloseDB()

	// Terapkan middleware CORS ke semua rute
	http.HandleFunc("/", middleware.EnableCORS(routes.SetupRoutes))

	log.Println("Server berjalan di http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}