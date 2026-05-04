package main

import "github.com/google/uuid"

const taskQueue = "order-saga"

type CreateOrderRequest struct {
	UserID    string `json:"user_id"`
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
	Amount    int    `json:"amount"`
}

type UpdateOrderStatusRequest struct {
	Status string `json:"status"`
}

func newOrderID() string {
	return uuid.New().String()
}
