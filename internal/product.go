package internal

type ProductAttributes struct {
	Description string
	Price       float64
}

type Product struct {
	Id int
	ProductAttributes
}

type ProductTopSoldResponse struct {
	Id                int    `json:"id"`
	Description       string `json:"description"`
	TotalQuantitySold int    `json:"total_quantity_sold"`
}
