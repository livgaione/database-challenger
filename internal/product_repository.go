package internal

type RepositoryProduct interface {
	FindAll() (p []Product, err error)
	Save(p *Product) (err error)
	GetTopProducts() ([]ProductTopSoldResponse, error)
}
