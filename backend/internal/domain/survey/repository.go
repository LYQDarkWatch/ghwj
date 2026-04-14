package survey

import "slices"

type Repository interface {
	Create(item Survey) (Survey, error)
	Update(item Survey) error
	GetByID(id int64) (Survey, error)
	List() ([]Survey, error)
}

type InMemoryRepository struct {
	nextID int64
	store  map[int64]Survey
}

func NewInMemoryRepository() *InMemoryRepository {
	return &InMemoryRepository{
		nextID: 1,
		store:  map[int64]Survey{},
	}
}

func (repository *InMemoryRepository) Create(item Survey) (Survey, error) {
	item.ID = repository.next()
	repository.store[item.ID] = item
	return item, nil
}

func (repository *InMemoryRepository) Update(item Survey) error {
	if _, exists := repository.store[item.ID]; !exists {
		return ErrSurveyNotFound
	}

	repository.store[item.ID] = item
	return nil
}

func (repository *InMemoryRepository) GetByID(id int64) (Survey, error) {
	item, exists := repository.store[id]
	if !exists {
		return Survey{}, ErrSurveyNotFound
	}

	return item, nil
}

func (repository *InMemoryRepository) List() ([]Survey, error) {
	items := make([]Survey, 0, len(repository.store))
	for _, item := range repository.store {
		items = append(items, item)
	}

	slices.SortFunc(items, func(left Survey, right Survey) int {
		switch {
		case left.ID > right.ID:
			return -1
		case left.ID < right.ID:
			return 1
		default:
			return 0
		}
	})

	return items, nil
}

func (repository *InMemoryRepository) next() int64 {
	id := repository.nextID
	repository.nextID++
	return id
}
