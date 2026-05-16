package main

import (
	"shop/service"
	"shop/storage"
)


func main() {
	storage.SeedProducts()
	service.TotalPrice(storage.SeedProducts())
	service.MostExpensive(storage.SeedProducts())
}