package main

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"main/api"
	"net"
	"net/http"
	"strconv"
)

//go:generate go tool oapi-codegen -config cfg.yaml openapi.yaml

type Server struct{}

// GetProduct implements api.ServerInterface.
func (s Server) GetProduct(w http.ResponseWriter, r *http.Request, productId int64) {
	prdct, ok := product[productId]
	if !ok {
		w.WriteHeader(http.StatusNotFound)
	}
	resp, err := json.Marshal(prdct)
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
	var req api.PlaceOrderJSONRequestBody
	body, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	err = json.Unmarshal(body, &req)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	err = ValidateOrder(req)
	if err != nil {
		if errors.Is(err, InvalidCouponCode) {
			w.WriteHeader(http.StatusUnprocessableEntity)
			return
		} else {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
	}

	w.WriteHeader(http.StatusOK)
}

func ValidateOrder(req api.PlaceOrderJSONRequestBody) error {
	if req.CouponCode != nil {
		_, ok := coupon[*req.CouponCode]
		if !ok {
			return InvalidCouponCode
		}
	}
	for _, item := range req.Items {
		prdctId, err := strconv.Atoi(item.ProductId)
		if err != nil {
			return ProductNotFoundError
		}
		_, ok := product[int64(prdctId)]
		if !ok {
			return ProductNotFoundError
		}
		if item.Quantity < 1 {
			return InvalidQuantity
		}
	}
	return nil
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
