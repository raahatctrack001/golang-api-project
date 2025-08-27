package routers

import (
	"net/http"
	"golang/internal/api/handlers"
)

func studentsRouter() *http.ServeMux {

	mux := http.NewServeMux()
	mux.HandleFunc("POST /students", handlers.GetStudentsHandler)

	return mux
}