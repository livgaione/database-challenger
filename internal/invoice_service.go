package internal

type ServiceInvoice interface {
	FindAll() (i []Invoice, err error)
	Save(i *Invoice) (err error)
	Update(i InvoiceAttributes, id int) (iv Invoice, err error)
}
