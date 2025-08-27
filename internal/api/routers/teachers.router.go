package routers

import (
	"net/http"
	"golang/internal/api/handlers"
)

func teachersRouter() *http.ServeMux {

	mux := http.NewServeMux()

	mux.HandleFunc("GET /teachers", handlers.GetAllTeachersHandler)
	mux.HandleFunc("POST /teachers", handlers.AddTeacherHandler)
	return mux

}