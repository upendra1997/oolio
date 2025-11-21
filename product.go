package main

import "main/api"

// Helper function to get a pointer to a string
func strPtr(s string) *string {
	return &s
}

// Helper function to get a pointer to a float32
func float32Ptr(f float32) *float32 {
	return &f
}

var product map[int64]api.Product = map[int64]api.Product{
	1: {
		Category: strPtr("Desserts"),
		Id:       strPtr("1"),
		Name:     strPtr("Waffle with Berries"),
		Price:    float32Ptr(6.50),
	},
	2: {
		Category: strPtr("Desserts"),
		Id:       strPtr("2"),
		Name:     strPtr("Vanilla Bean Crème Brûlée"),
		Price:    float32Ptr(7.00),
	},
	3: {
		Category: strPtr("Desserts"),
		Id:       strPtr("3"),
		Name:     strPtr("Macaron Mix of Five"),
		Price:    float32Ptr(8.00),
	},
	4: {
		Category: strPtr("Desserts"),
		Id:       strPtr("4"),
		Name:     strPtr("Classic Tiramisu"),
		Price:    float32Ptr(5.50),
	},
	5: {
		Category: strPtr("Desserts"),
		Id:       strPtr("5"),
		Name:     strPtr("Pistachio Baklava"),
		Price:    float32Ptr(4.00),
	},
	6: {
		Category: strPtr("Desserts"),
		Id:       strPtr("6"),
		Name:     strPtr("Lemon Meringue Pie"),
		Price:    float32Ptr(5.00),
	},
	7: {
		Category: strPtr("Desserts"),
		Id:       strPtr("7"),
		Name:     strPtr("Red Velvet Cake"),
		Price:    float32Ptr(4.50),
	},
	8: {
		Category: strPtr("Desserts"),
		Id:       strPtr("8"),
		Name:     strPtr("Salted Caramel Brownie"),
		Price:    float32Ptr(5.50),
	},
	9: {
		Category: strPtr("Desserts"),
		Id:       strPtr("9"),
		Name:     strPtr("Vanilla Panna Cotta"),
		Price:    float32Ptr(6.50),
	},
}
