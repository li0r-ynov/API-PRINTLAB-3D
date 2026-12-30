package controllers

import (
	"errors"
	"net/http"
	"printlab/helpers"
	"printlab/models"
	"printlab/services"
)

// ListBrands affiche la fiche de la marque dont le slug est dans l'URL.
func ListBrands(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	brand, err := services.GetBrandsDetail(slug)
	if errors.Is(err, models.ErrNotFound) {
		helpers.RenderError(w, http.StatusNotFound, "Cette marque est introuvable.")
		return
	}
	if err != nil {
		helpers.RenderError(w, http.StatusInternalServerError, "Impossible de charger cette marque.")
		return
	}

	helpers.Render(w, http.StatusOK, "marque", brand)
}

func ListMaterials(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	material := r.PathValue("material")

	materialDetail, err := services.GetFilamentDetailByBrands(slug, material)
	if errors.Is(err, models.ErrNotFound) {
		helpers.RenderError(w, http.StatusNotFound, "Cette matière est introuvable.")
		return
	}
	if err != nil {
		helpers.RenderError(w, http.StatusInternalServerError, "Impossible de charger cette matière")
		return
	}
	pageData := models.MaterialPage{
		BrandSlug:    slug,
		MaterialData: materialDetail,
	}
	helpers.Render(w, http.StatusOK, "material", pageData)
}

func ListMaterialsFilaments(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	material := r.PathValue("material")
	filament := r.PathValue("filament")

	filamentDetail, err := services.GetFilamentDetailByBrandsByType(slug, material, filament)
	if errors.Is(err, models.ErrNotFound) {
		helpers.RenderError(w, http.StatusNotFound, "Ce filament est introuvable.")
		return
	}
	if err != nil {
		helpers.RenderError(w, http.StatusInternalServerError, "Impossible de charger ce filament")
		return
	}
	pageData := models.FilamentPage{
		BrandSlug:    slug,
		MaterialSlug: material,
		FilamentSlug: filament,
		FilamentData: filamentDetail,
	}
	helpers.Render(w, http.StatusOK, "filament", pageData)
}

func ListMaterialsFilamentsVariants(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	material := r.PathValue("material")
	filament := r.PathValue("filament")
	variant := r.PathValue("variant")

	variantDetail, err := services.GetFilamentDetailByBrandsByTypeByVariant(slug, material, filament, variant)
	if errors.Is(err, models.ErrNotFound) {
		helpers.RenderError(w, http.StatusNotFound, "Cette variante est introuvable.")
		return
	}
	if err != nil {
		helpers.RenderError(w, http.StatusInternalServerError, "Impossible de charger cette variante.")
		return
	}

	helpers.Render(w, http.StatusOK, "variant", variantDetail)
}
