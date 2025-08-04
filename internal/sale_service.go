package internal

type ServiceSale interface {
	FindAll() (s []Sale, err error)
	Save(s *Sale) (err error)
}
