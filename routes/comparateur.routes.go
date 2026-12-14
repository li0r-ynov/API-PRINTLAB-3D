package routes

import (
	"net/http"
	"printlab/controllers"
)

func ComparateurRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /comparateur", controllers.Comparateur)
}
