package main

import (
	"encoding/json"
	"log/slog"
	"main/api"
	"net"
	"net/http"
)

//go:generate go tool oapi-codegen -config cfg.yaml openapi.yaml

// Helper function to get a pointer to a string
func strPtr(s string) *string {
	return &s
}

// Helper function to get a pointer to a float32
func float32Ptr(f float32) *float32 {
	return &f
}

var product []api.Product = []api.Product{
	{
		Category: strPtr("Desserts"),
		Id:       strPtr("1"),
		Name:     strPtr("Waffle with Berries"),
		Price:    float32Ptr(6.50),
	},
	{
		Category: strPtr("Desserts"),
		Id:       strPtr("2"),
		Name:     strPtr("Vanilla Bean Crème Brûlée"),
		Price:    float32Ptr(7.00),
	},
	{
		Category: strPtr("Desserts"),
		Id:       strPtr("3"),
		Name:     strPtr("Macaron Mix of Five"),
		Price:    float32Ptr(8.00),
	},
	{
		Category: strPtr("Desserts"),
		Id:       strPtr("4"),
		Name:     strPtr("Classic Tiramisu"),
		Price:    float32Ptr(5.50),
	},
	{
		Category: strPtr("Desserts"),
		Id:       strPtr("5"),
		Name:     strPtr("Pistachio Baklava"),
		Price:    float32Ptr(4.00),
	},
	{
		Category: strPtr("Desserts"),
		Id:       strPtr("6"),
		Name:     strPtr("Lemon Meringue Pie"),
		Price:    float32Ptr(5.00),
	},
	{
		Category: strPtr("Desserts"),
		Id:       strPtr("7"),
		Name:     strPtr("Red Velvet Cake"),
		Price:    float32Ptr(4.50),
	},
	{
		Category: strPtr("Desserts"),
		Id:       strPtr("8"),
		Name:     strPtr("Salted Caramel Brownie"),
		Price:    float32Ptr(5.50),
	},
	{
		Category: strPtr("Desserts"),
		Id:       strPtr("9"),
		Name:     strPtr("Vanilla Panna Cotta"),
		Price:    float32Ptr(6.50),
	},
}

type Server struct{}

// GetProduct implements api.ServerInterface.
func (s Server) GetProduct(w http.ResponseWriter, r *http.Request, productId int64) {
	body := api.Product{}
	resp, err := json.Marshal(body)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
	w.Write(resp)
}

// ListProducts implements api.ServerInterface.
func (s Server) ListProducts(w http.ResponseWriter, r *http.Request) {
	resp, err := json.Marshal(product)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
	w.Write(resp)
}

// PlaceOrder implements api.ServerInterface.
func (s Server) PlaceOrder(w http.ResponseWriter, r *http.Request) {
	panic("unimplemented")
}

func NewServer() api.ServerInterface {
	return Server{}
}

func main() {
	server := NewServer()
	handler := api.Handler(server)
	l, err := net.Listen("tcp", ":8080")
	if err != nil {
		slog.Error("Cannot listen on port")
		return
	}
	slog.Error("server crashed", http.Serve(l, handler))
}
