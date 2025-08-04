package service

import "app/internal"

func NewSalesDefault(rp internal.RepositorySale) *SalesDefault {
	return &SalesDefault{rp}
}

type SalesDefault struct {
	rp internal.RepositorySale
}

func (sv *SalesDefault) FindAll() (s []internal.Sale, err error) {
	s, err = sv.rp.FindAll()
	return
}

func (sv *SalesDefault) Save(s *internal.Sale) (err error) {
	err = sv.rp.Save(s)
	return
}
