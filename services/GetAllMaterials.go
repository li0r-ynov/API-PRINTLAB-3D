package services

import (
	"printlab/api"
	"printlab/models"
)

func GetAllMaterials() ([]models.Material, error) {
	materials, err := api.GetAllMaterials()

	return materials, err
}
