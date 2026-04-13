package domain

// AutoShopSearchItem is the JSON shape for GET /auto-shops/search results.
type AutoShopSearchItem struct {
	Name           string       `json:"name"`
	ImageURL       string       `json:"image_url"`
	Categories     []IDName     `json:"categories"`
	Coordinates    Coordinates  `json:"coordinates"`
	Rating         float64      `json:"rating"`
	PaymentMethods []IDName     `json:"payment_methods"`
	Brands         []Brand      `json:"brands"`
	PriceTier      int          `json:"price_tier"`
}

type Coordinates struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type IDName struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Brand struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
