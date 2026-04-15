package storage

import (
	"productStorage/internal/models"
)
// интерфейс, определяющий контракт для работы с продуктами.
type ProductStorage interface{
	Add(product *models.Product)
	GetAll()	[]*models.Product
}
// конкретная реализация интерфейса ProductStorage, которая хранит данные в оперативной памяти
type Storage struct{
	products []*models.Product
}
// конструктор, который возвращает интерфейс ProductStorage.
func NewStorage() ProductStorage {
	return &Storage{
		products: make([]*models.Product, 0),
	}
}
// добавляет новый продукт в слайс
func (storage *Storage) Add (product *models.Product) {
	storage.products = append(storage.products, product)
}
// возращает список всех продуктов
func (storage *Storage) GetAll() []*models.Product