package models

type Brands struct {
	Count  int           `json:"count"`
	Brands []BrandDetail `json:"brands"`
}

type BrandDetail struct {
	Name          string          `json:"name"`
	Slug          string          `json:"slug"`
	Origin        string          `json:"origin"`
	MaterialCount int             `json:"material_count"`
	Path          string          `json:"path"`
	LogoSlug      string          `json:"logo_slug"`
	Materials     []BrandMaterial `json:"materials"`
}

type BrandMaterial struct {
	ID            string `json:"id"`
	Material      string `json:"material"`
	Slug          string `json:"slug"`
	FilamentCount int    `json:"filament_count"`
	Path          string `json:"path"`
}
