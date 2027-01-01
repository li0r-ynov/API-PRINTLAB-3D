package controllers

import (
	"net/http"
	"printlab/helpers"
	"printlab/services"
	"printlab/models"
)

func Catalogue(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	
	materiau := query.Get("materiau")
	marque := query.Get("marque")
	recherche := query.Get("recherche")
	
	brands, err := services.GetAllBrands()

	if err != nil {
		helpers.RenderError(w, http.StatusInternalServerError, "Erreur interne du serveur")
		return 
	}

	filteredBrands := []models.BrandDetail{}

	for _, brand := range brands.Brands{
		if marque == "" || marque == brand.Slug {
			filteredBrands = append(filteredBrands, brand)
		}
	}

	
	helpers.Render(w, http.StatusOK, "catalogue", filteredBrands)

	
}
