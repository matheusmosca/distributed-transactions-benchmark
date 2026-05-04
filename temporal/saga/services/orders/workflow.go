package main

// OrderWorkflowInput is the input for the OrderSagaWorkflow.
// Defined here so the Temporal client in handlers.go can reference it
// without importing the worker package.
type OrderWorkflowInput struct {
	OrderID   string `json:"order_id"`
	UserID    string `json:"user_id"`
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
	Amount    int    `json:"amount"`
}
