package models

type Variants struct {
	Name         string  `json:"name"`
	ColorHex     string  `json:"color_hex"`
	Slug         string  `json:"slug"`
	Discontinued bool    `json:"discontinued"`
	Sizes        []Sizes `json:"sizes"`
	Path         string  `json:"path"`
}

type Sizes struct {
	Filament_weight float64         `json:"filament_weight"`
	Diameter        float64         `json:"diameter"`
	Discontinued    bool            `json:"discontinued"`
	Purchase_links  []PurchaseLinks `json:"purchase_links"`
}

type PurchaseLinks struct {
	Url          string `json:"url"`
	Spool_refill bool   `json:"spool_refill"`
}
