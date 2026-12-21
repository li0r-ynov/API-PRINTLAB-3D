package services

import (
	"printlab/api"
	"printlab/models"
)

func GetBrands() (models.Brands, error) {
	brands, err := api.GetAllBrands()

	return brands, err
}
