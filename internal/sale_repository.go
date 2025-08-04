package internal

type RepositorySale interface {
	FindAll() (s []Sale, err error)
	Save(s *Sale) (err error)
}
