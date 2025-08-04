package service

import "app/internal"

func NewProductsDefault(rp internal.RepositoryProduct) *ProductsDefault {
	return &ProductsDefault{rp}
}

type ProductsDefault struct {
	rp internal.RepositoryProduct
}

func (s *ProductsDefault) FindAll() (p []internal.Product, err error) {
	p, err = s.rp.FindAll()
	return
}

func (s *ProductsDefault) Save(p *internal.Product) (err error) {
	err = s.rp.Save(p)
	return
}

func (s *ProductsDefault) GetTopProducts() ([]internal.ProductTopSoldResponse, error) {
	return s.rp.GetTopProducts()
}
