package storage

import "shop/models"

func SeedProducts() []models.Products {
return []models.Products {
	{
		ID: 2,
		Name: "HP",
		Price: 6400,
		Quantity: 2,
	},
	{
		ID: 1,
		Name: "Mackbook",
		Price: 3500,
		Quantity: 1,
	},
	{
		ID: 3,
		Name: "Lenovo",
		Price: 5300,
		Quantity: 2,
	},
}
}