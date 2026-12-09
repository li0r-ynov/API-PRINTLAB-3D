package models

type Brands struct {
	Count  int           `json:"count"`
	Brands []BrandDetail `json:"brands"`
}

type BrandDetail struct {
	Name		  string `json:"name"`
	Slug		  string `json:"slug"`
	Origin		  string `json:"origin"`
	MaterialCount int    `json:"material_count"`
	Path		  string `json:"path"`
	LogoSlug	  string `json:"logo_slug"`
}

