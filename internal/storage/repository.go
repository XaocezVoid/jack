package storage

// структура котрая хранит слайс объектов любого типа Т.
type Rerposetory[T any] struct {
	items []T
}
//создаётся экземпляр хранилища
func NewRepository[T any]() *Rerposetory[T] {
	return &Rerposetory[T]{
		items: make([]T, 0), // здесь создаётся путсой слайс
	}
}

// Add добавляет переданный элемент item типа T в конец слайса items.
func (r *Rerposetory[T]) Add(item T) {
	r.items = append(r.items, item)
}

// GetAll возвращает весь список элементов, накопленных в хранилище.
func (r *Rerposetory[T]) GetAll() []T {
	return r.items
}