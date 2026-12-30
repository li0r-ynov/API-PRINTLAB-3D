package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"printlab/models"
	"time"
)

const baseURL = "https://api.openfilamentdatabase.org"

var client = &http.Client{
	Timeout: 5 * time.Second,
}

func get(endpoint string, dest any) error {
	// 1. Préparer la requête : méthode, URL et corps (nil pour un GET).
	request, err := http.NewRequest(http.MethodGet, baseURL+endpoint, nil)
	if err != nil {
		return fmt.Errorf("création de la requête : %w", err)
	}
	request.Header.Set("Accept", "application/json")
	// 2. Envoyer la requête avec le client.
	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("%w : %v", models.ErrUnavailable, err)
	}
	defer response.Body.Close()

	// 3. Vérifier le code de statut avant de lire le corps.
	switch {
	case response.StatusCode == http.StatusOK:
		// 200 : succès, on peut décoder le corps.
	case response.StatusCode == http.StatusNotFound:
		return models.ErrNotFound
	case response.StatusCode == http.StatusBadRequest:
		return models.ErrBadRequest
	case response.StatusCode >= 500:
		return fmt.Errorf("%w : %s", models.ErrUnavailable, response.Status)
	default:
		return fmt.Errorf("réponse inattendue : %s", response.Status)
	}

	// 4. Décoder le flux JSON directement dans la variable de destination.
	if err := json.NewDecoder(response.Body).Decode(dest); err != nil {
		return fmt.Errorf("décodage de la réponse : %w", err)
	}
	return nil
}

func GetAllBrands() (models.Brands, error) {
	var brands models.Brands

	err := get("/api/v1/brands/index.json", &brands)
	if err != nil {
		return brands, err
	}

	fmt.Printf("BRANDS : %+v\n", brands)

	return brands, nil
}

func GetAllMaterials() ([]models.Material, error) {
	var materials []models.Material

	brands, err := GetAllBrands()
	if err != nil {
		return nil, err
	}

	for _, brand := range brands.Brands {
		brandDetail, err := GetBrandsDetail(brand.Slug)
		if err != nil {
			return nil, err
		}

		fmt.Printf("%+v\n", brandDetail)

		for _, material := range brandDetail.Materials {
			materialDetail, err := GetFilamentDetailByBrands(brand.Slug, material.Slug)
			if err != nil {
				return nil, err
			}

			materials = append(materials, materialDetail)
		}
	}

	return materials, nil
}

func GetAllBrandsFilaments() ([]models.Filament, error) {
	var filaments []models.Filament

	materials, err := GetAllMaterials()
	if err != nil {
		return nil, err
	}

	for _, material := range materials {
		for _, filament := range material.Filaments {
			filaments = append(filaments, filament)
		}
	}
	return filaments, err
}

func GetBrandsDetail(brandPath string) (models.BrandDetail, error) {
	var brandsName models.BrandDetail
	err := get(fmt.Sprintf("/api/v1/brands/%s/index.json", brandPath), &brandsName)
	return brandsName, err
}

func GetFilamentDetailByBrands(brandPath string, materialPath string) (models.Material, error) {
	var materialType models.Material
	err := get(fmt.Sprintf("/api/v1/brands/%s/materials/%s/index.json", brandPath, materialPath), &materialType)
	return materialType, err
}

func GetFilamentDetailByBrandsByType(brandPath string, materialPath string, filamentPath string) (models.MaterialBasic, error) {
	var filamentType models.MaterialBasic
	err := get(fmt.Sprintf("/api/v1/brands/%s/materials/%s/filaments/%s/index.json", brandPath, materialPath, filamentPath), &filamentType)
	return filamentType, err
}

func GetFilamentDetailByBrandsByTypeByVariant(brandPath string, materialPath string, filamentPath string, variantPath string) (models.VariantMaterial, error) {
	var variantType models.VariantMaterial
	err := get(fmt.Sprintf("/api/v1/brands/%s/materials/%s/filaments/%s/variants/%s.json", brandPath, materialPath, filamentPath, variantPath), &variantType)
	return variantType, err
}
