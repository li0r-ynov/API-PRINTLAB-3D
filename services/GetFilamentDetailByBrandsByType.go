package services

import (
	"printlab/api"
	"printlab/models"
)

func GetFilamentDetailByBrandsByType(brandPath string, materialPath string, filamentPath string) (models.MaterialBasic, error) {
	filamentDetailByBrandsByType, err := api.GetFilamentDetailByBrandsByType(brandPath, materialPath, filamentPath)

	return filamentDetailByBrandsByType, err
}
