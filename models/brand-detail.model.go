package models

type BrandDetail struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Slug          string `json:"slug"`
	Origin        string `json:"origin"`
	MaterialCount int    `json:"material_count"`
	Path          string `json:"path"`
	LogoSlug      string `json:"logo_slug"`
}