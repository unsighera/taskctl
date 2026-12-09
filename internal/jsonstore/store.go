package jsonstore

type Store struct {
	path string
}

func New(path string) *Store {
	return &Store{path: path}
}
