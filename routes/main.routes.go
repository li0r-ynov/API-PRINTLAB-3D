package routes

import (
	"net/http"
	"printlab/controllers"
)

// MainRouter crée le routeur principal et y ajoute toutes les routes du site.
func MainRouter() *http.ServeMux {
	mux := http.NewServeMux()

	// Fichiers statiques : /static/css/style.css → assets/css/style.css
	fs := http.FileServer(http.Dir("assets"))
	mux.Handle("GET /static/", http.StripPrefix("/static/", fs))

	// L'accueil redirige vers la liste des marques (redirection permanente)
	mux.Handle("GET /{$}", http.RedirectHandler("/brands", http.StatusMovedPermanently))

	MarquesRoutes(mux)
	ComparateurRoutes(mux)
	MarquesRoutes(mux)
	CatalogueRoutes(mux)
	mux.HandleFunc("/", controllers.NotFound)
	return mux
}
