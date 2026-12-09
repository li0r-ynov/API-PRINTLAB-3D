package routes

import	(
	"net/http"
)

func ComparateurRoutes(mux *http.ServeMux){
	mux.HandleFunc("GET /comparateur", controllers.Comparateur)
}