package internal

type InvoiceAttributes struct {
	Datetime   string
	Total      float64
	CustomerId int
}

type Invoice struct {
	Id int
	InvoiceAttributes
}
