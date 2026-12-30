package services

import (
	"printlab/api"
	"printlab/models"
)

func GetAllBrands() (models.Brands, error) {
	brands, err := api.GetAllBrands()

	return brands, err
}
