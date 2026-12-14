package routes

import (
	"net/http"
	"printlab/controllers"
)

// MarquesRoutes erengistre les routes de la partie marques.
func MarquesRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /marques", controllers.ListBrands)
	mux.HandleFunc("GET /marques/{name}", controllers.ShowBrands)
	mux.HandleFunc("GET /marques/{name}/{material}", controllers.ListMaterials)
	mux.HandleFunc("GET /marques/{name}/{material}/{filament}", controllers.ListMaterialsFilaments)
	mux.HandleFunc("GET /marques/{name}/{material}/{filament}/{variant}", controllers.ListMaterialsFilamentsVariants)
	
	
}
