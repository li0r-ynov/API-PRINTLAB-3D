package services

import (
	"printlab/api"
	"printlab/models"
)

func GetFilamentDetailByBrandsByTypeByVariant(brandPath string, materialPath string, filamentPath string, variantPath string) (models.VariantMaterial, error) {
	GetFilamentDetailByBrandsByTypeByVariant, err := api.GetFilamentDetailByBrandsByTypeByVariant(brandPath, materialPath, filamentPath, variantPath)

	return GetFilamentDetailByBrandsByTypeByVariant, err
}
