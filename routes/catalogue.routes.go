package routes

import (
	"net/http"
)

func CatalogueRoutes(mux *http.ServeMux){
	mux.HandleFunc("GET /catalogue", controllers.Catalogue)
	mux.HandleFunc("GET /catalogue/recherche", controllers.CatalogueRecherche)
	
	
}