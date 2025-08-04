package service

import "app/internal"

func NewCustomersDefault(rp internal.RepositoryCustomer) *CustomersDefault {
	return &CustomersDefault{rp}
}

type CustomersDefault struct {
	rp internal.RepositoryCustomer
}

func (s *CustomersDefault) FindAll() (c []internal.Customer, err error) {
	c, err = s.rp.FindAll()
	return
}

func (s *CustomersDefault) Save(c *internal.Customer) (err error) {
	err = s.rp.Save(c)
	return
}

func (s *CustomersDefault) GetTotalByCondition() ([]internal.TotalByConditionResponse, error) {
	return s.rp.GetTotalByCondition()
}

func (s *CustomersDefault) GetTopActiveCustomers() ([]internal.CustomerTopSpentResponse, error) {
	return s.rp.GetTopActiveCustomers()
}
