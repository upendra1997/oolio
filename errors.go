package main

import (
	"errors"
	"fmt"
)

var InvalidInput error = errors.New("invalid input")
var ProductNotFoundError error = fmt.Errorf("%w: product not found", InvalidInput)
var InvalidQuantity error = fmt.Errorf("%w: invalid quantity", InvalidInput)
var InvalidCouponCode error = errors.New("Invalid coupon code")
