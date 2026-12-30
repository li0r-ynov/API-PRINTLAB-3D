package controllers

import (
	"net/http"
	"printlab/helpers"
	"printlab/services"
)

func Catalogue(w http.ResponseWriter, r *http.Request) {
	brands, err := services.GetAllBrands()
	
	if err != nil {
		helpers.RenderError(w, http.StatusInternalServerError, "Erreur interne du serveur")
		return 
	}
	helpers.Render(w, http.StatusOK, "catalogue", brands)
	
}
