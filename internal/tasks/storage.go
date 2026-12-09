package tasks

type Store interface {
	Load() ([]Task, error)
	Save([]Task) error
}
