package jsonstore

import "github.com/unsighera/taskctl/internal/tasks"

type Store struct {
	path string
}

func New(path string) *Store {
	return &Store{path: path}
}

// Load заглушка: реальное чтение из файла появится позже.
func (s *Store) Load() ([]tasks.Task, error) {
	return nil, nil
}

// Save заглушка: реальная запись в файл появится позже.
func (s *Store) Save(tasks []tasks.Task) error {
	return nil
}
