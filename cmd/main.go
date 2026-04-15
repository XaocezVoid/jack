package main

import (
	"flag"
	"fmt"
	"log"

	// "go_storage/internal/models"
	"go_storage/internal/parser"
	// "go_storage/internal/storage"
	"go_storage/internal/postgres"
)

func main(){
	// rep := storage.NewRepository[*models.Product]()
	// флаг для пути
	fileNamePTR := flag.String("file", "data.txt", "Передайте адрес data файла")
	// параметры подключение флагов
	pgHost := flag.String("pg-host", "localhost", "Postgre host")
	pgPort := flag.String("pg-port", "5432", "Postgre port")
	pgUser := flag.String("pg-user", "postgres", "Postgre user")
	pgPass := flag.String("pg-pass", "", "Postgre password") 
	pgName := flag.String("pg-db", "productdb", "Postgre database name")

	flag.Parse()
	// собираем полученых из флагов
	cfg := postgres.Config{
		Host: *pgHost,
		Port: *pgPort,
		User: *pgUser,
		Password: *pgPass,
		DBName: *pgName,
	}
	// создаём подуключение к BD
	repo, err := postgres.NewPGStorage(cfg)
	if err != nil {
		log.Fatal("Don't connected to BD %v", err)
	}
	fmt.Println("Connected to Postgre. Table created successfully")
	// используется для того чтобы компилятор прочитал переданный флаг

	// происходит обработка
	currentFile := *fileNamePTR

	// var repos storage.productStorage = storage.

	fmt.Printf("Система настроена на чтение из файла: %s", currentFile)
	fmt.Printf("Чтение из файла (%s)", currentFile)
	// вызывает парсер для преобразование строки файла в слайс структуру
	Products, err := parser.ParseProductsFromFile(currentFile)
	if err != nil{
		log.Fatalf("Fatal Error: %v\n", err)
	}
	// переносит каждый распарсенный продукт в базу данных
	for _, product := range Products{
		repo.Add(product)
	}
	// дастаёт имеющийся записи из BD
	items := repo.GetAll()
	// выводим отформатированные данные
	fmt.Printf("На склад отгружено %d товаров \n",len(items))
	for _, item := range items{
		fmt.Printf("-Name: %10s | SBIN: %20s | Годен до %s \n", item.Name, item.SBIN, item.DateToString())
	}
	// ожидает нажатие любой клавишы
	fmt.Scanln()
}