package services

import (
	"printlab/api"
	"printlab/models"
)

func GetAllBrandsFilaments() ([]models.Filament, error) {
	filaments, err := api.GetAllBrandsFilaments()

	return filaments, err
}
