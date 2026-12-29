package routes

import (
	"net/http"
	"printlab/controllers"
)

// MarquesRoutes erengistre les routes de la partie marques.
func MarquesRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /marques/{slug}", controllers.ListBrands)
	mux.HandleFunc("GET /marques/{slug}/{material}", controllers.ListMaterials)
	mux.HandleFunc("GET /marques/{slug}/{material}/{filament}", controllers.ListMaterialsFilaments)
	mux.HandleFunc("GET /marques/{slug}/{material}/{filament}/{variant}", controllers.ListMaterialsFilamentsVariants)
	
	
}

