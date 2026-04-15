package parser

import (
	"bufio"
	"fmt"
	"os"
	"productStorage/internal/models"
	"strings"
)

func ParseProductsFromFile(path string)([]*models.Product,error){
	// открывает файл для чтения
	file, err := os.Open(path)
	if err != nil{
		return nil, fmt.Errorf("Error: %w", err)
	}

	// закрывает файл после завершения функций
	defer file.Close()

	var Products []*models.Product
	lineNum := 1
	scanner := bufio.NewScanner(file)

	// сканирует файл который передали
	for scanner.Scan(){
		line := scanner.Text()
		// пропускает пустые строки
		if strings.TrimSpace(line) == ""{
			lineNum++
			continue
		}

		// удаляет строку с точкой запятой
		parts := strings.Split(line, ";")

		if len(parts) != 3{
			fmt.Printf("[Строка: %d] Недостаточно данных для сохранения продукта", lineNum)
			lineNum++
			continue
		}
	
		name := strings.TrimSpace(parts[0])
		sbin := strings.TrimSpace(parts[1])
		date := strings.TrimSpace(parts[2])

		product, err := models.NewProduct(name, sbin, date)

		if err != nil{
			// Если данные не валидны, выводим ошибку и пропускаем товар
			fmt.Printf("Товар %s на строке %d отклонён. Error: %w\n", name, lineNum, err)
		} else{
			// если всё окей то добавляет продукт
			Products = append(Products, product)
		}
		lineNum++

	}

	// проверяем, не возникло ли ошибок в процессе сканирования
	if err:= scanner.Err(); err != nil{
		return nil, fmt.Errorf("Ошибка чтения файла %w",err)
	}

	return Products, nil
}