package handlers

import (
	"net/http"
)

func StatusHandler(w http.ResponseWriter, _ *http.Request) { // Gunakan _ untuk parameter yang tidak digunakan
	SendSuccessResponse(w, "API berjalan", nil)
}