package models

type Material struct {
	Filaments []Filament `json:"filaments"`
}

type Filament struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Slug     string `json:"slug"`
	Variants int    `json:"variants"`
	Path     string `json:"path"`
}
