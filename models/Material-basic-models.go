package models

type MaterialBasic struct {
	Name               string     `json:"name"`
	DiameterTolerance  float64    `json:"diameter_tolerance"`
	Density            float64    `json:"density"`
	MinTemperature     float64    `json:"min_print_temperature"`
	MaxTemperature     float64    `json:"max_print_temperature"`
	MinBedTemperature  float64    `json:"min_bed_temperature"`
	MaxBedTemperature  float64    `json:"max_bed_temperature"`
	MaxVolumetricSpeed float64    `json:"max_volumetric_speed"`
	MinFanSpeed        float64    `json:"min_fan_speed"`
	MaxFanSpeed        float64    `json:"max_fan_speed"`
	DryTemperature     float64    `json:"dry_temperature"`
	DryTime            float64    `json:"dry_time"`
	Slug               string     `json:"slug"`
	Material           string     `json:"material"`
	Discontinued       bool       `json:"discontinued"`
	Variants           []VariantName `json:"variants"`
}

type VariantName struct {
	Name      string `json:"name"`
	ColorHex  string `json:"color_hex"`
	Slug      string `json:"slug"`
	SizeCount int    `json:"size_count"`
}



