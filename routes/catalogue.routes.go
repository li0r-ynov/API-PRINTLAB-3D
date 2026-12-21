package routes

import (
	"net/http"
	"printlab/controllers"
)

func CatalogueRoutes(mux *http.ServeMux) {
    mux.HandleFunc("GET /catalogue", controllers.Catalogue)
}
