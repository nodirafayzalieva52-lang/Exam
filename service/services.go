package service

import(
	"fmt"
	"shop/models"
)

func TotalPrice(products []models.Products) float64 {
	var sum float64

	for _, item := range products {
		sum += item.Price * float64(item.Quantity)
	}
	return sum
}

func MostExpensive(products []models.Products) models.Products {
	var max float64
	var prod models.Products

	for i, val := range products {
		if val.Price> max {
			val.Price = max
			prod = products[i]
			fmt.Println("Самый дорогой товар:", max)
		}
	}
	return  prod
}