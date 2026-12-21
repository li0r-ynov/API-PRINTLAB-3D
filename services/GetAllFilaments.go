package services

import (
	"printlab/api"
	"printlab/models"
)

func GetAllFilaments() ([]models.Filament, error) {
	filaments, err := api.GetAllFilaments()

	return filaments, err
}
