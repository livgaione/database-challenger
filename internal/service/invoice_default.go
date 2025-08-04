package service

import "app/internal"

func NewInvoicesDefault(rp internal.RepositoryInvoice) *InvoicesDefault {
	return &InvoicesDefault{rp}
}

type InvoicesDefault struct {
	rp internal.RepositoryInvoice
}

func (s *InvoicesDefault) FindAll() (i []internal.Invoice, err error) {
	i, err = s.rp.FindAll()
	return
}

func (s *InvoicesDefault) Save(i *internal.Invoice) (err error) {
	err = s.rp.Save(i)
	return
}

func (s *InvoicesDefault) Update(i internal.InvoiceAttributes, id int) (internal.Invoice, error) {
	return s.rp.Update(i, id)
}
