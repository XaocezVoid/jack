package models

import (
	"errors"
	"regexp"

	//"strings"
	"time"
)

var sbinRegex = regexp.MustCompile(`^[0-9]{12,20}$`)

type Product struct {
	Name       string
	SBIN       string
	ExpiryDate time.Time
}

func NewProduct(name, sbin, date string) (*Product, error) {
	// если длина SBIN не корректная то выдаёт ошибку
	if !sbinRegex.MatchString(sbin) {
		return nil, errors.New("Некорректная длина SBIN")
	}
	// пример даты
	layout := "02.01.2006"
	
	// выдаёт ошибку если не получилось спарсить дату
	expire, error := time.Parse(layout, date)
	if error != nil {
		return nil, errors.New("Не получилось спарсить дату!")
	}
	// выдаёт ошибку при истёкшим срок годности продукта
	if expire.Before(time.Now()) {
		return nil, errors.New("Товар с истёкшим сроком годности не может быть добавлен")
	}
	// возращает продукт если все введено верно
	return &Product{
		Name:       name,
		SBIN:       sbin,
		ExpiryDate: expire,
	}, nil
}

func (p *Product) DateToString() string {
	// формат даты
	return p.ExpiryDate.Format("02.01.2006")
}
