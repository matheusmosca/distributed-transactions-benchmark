package main

const taskQueue = "order-saga"

// OrderWorkflowInput mirrors the orders service input
type OrderWorkflowInput struct {
	OrderID   string `json:"order_id"`
	UserID    string `json:"user_id"`
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
	Amount    int    `json:"amount"`
}

// Requests sent to each downstream service
type UpdateOrderStatusRequest struct {
	Status string `json:"status"`
}

type ReserveInventoryRequest struct {
	OrderID   string `json:"order_id"`
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}

type ReleaseInventoryRequest struct {
	OrderID   string `json:"order_id"`
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}

type ProcessPaymentRequest struct {
	OrderID string `json:"order_id"`
	UserID  string `json:"user_id"`
	Amount  int    `json:"amount"`
}

type RefundPaymentRequest struct {
	OrderID string `json:"order_id"`
	UserID  string `json:"user_id"`
	Amount  int    `json:"amount"`
}
