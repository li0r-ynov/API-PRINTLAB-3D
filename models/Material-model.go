package models

type Material struct {
	Material  string     `json:"material"`
	Filaments []Filament `json:"filaments"`
}

type Filament struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Slug     string `json:"slug"`
	Variants int    `json:"variant_count"`
	Path     string `json:"path"`
}
