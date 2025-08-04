package internal

type RepositoryCustomer interface {
	FindAll() (c []Customer, err error)
	Save(c *Customer) (err error)
	GetTotalByCondition() ([]TotalByConditionResponse, error)
	GetTopActiveCustomers() ([]CustomerTopSpentResponse, error)
}
