package routes

import (
	"net/http"
	"printlab/controllers"
)

// MainRouter crée le routeur principal et y ajoute toutes les routes du site.
func MainRouter() *http.ServeMux {
	mux := http.NewServeMux()

	// Fichiers statiques
	fs := http.FileServer(http.Dir("static"))
	mux.Handle("GET /static/", http.StripPrefix("/static/", fs))

	// Page d'accueil
	mux.HandleFunc("GET /{$}", controllers.Home)

	// Routes du site
	MarquesRoutes(mux)
	ComparateurRoutes(mux)
	CatalogueRoutes(mux)
	GuideRoutes(mux)

	// Page 404
	mux.HandleFunc("/", controllers.NotFound)

	return mux
}