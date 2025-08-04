package internal

type SaleAttributes struct {
	Quantity  int
	ProductId int
	InvoiceId int
}

type Sale struct {
	Id int
	SaleAttributes
}
