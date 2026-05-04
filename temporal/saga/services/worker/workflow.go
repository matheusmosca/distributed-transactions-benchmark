package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

var (
	ordersServiceURL    string
	inventoryServiceURL string
	paymentsServiceURL  string
)

func OrderSagaWorkflow(ctx workflow.Context, input OrderWorkflowInput) error {
	ao := workflow.ActivityOptions{
		StartToCloseTimeout: 30 * time.Second,
		RetryPolicy: &temporal.RetryPolicy{
			MaximumAttempts: 3,
		},
	}
	ctx = workflow.WithActivityOptions(ctx, ao)

	// Step 1: Reserve inventory
	err := workflow.ExecuteActivity(ctx, ReserveInventoryActivity, input).Get(ctx, nil)
	if err != nil {
		_ = workflow.ExecuteActivity(ctx, UpdateOrderStatusActivity, input.OrderID, "rejected").Get(ctx, nil)
		return fmt.Errorf("reserve inventory failed: %w", err)
	}

	// Step 2: Process payment
	err = workflow.ExecuteActivity(ctx, ProcessPaymentActivity, input).Get(ctx, nil)
	if err != nil {
		_ = workflow.ExecuteActivity(ctx, ReleaseInventoryActivity, input).Get(ctx, nil)
		_ = workflow.ExecuteActivity(ctx, UpdateOrderStatusActivity, input.OrderID, "rejected").Get(ctx, nil)
		return fmt.Errorf("process payment failed: %w", err)
	}

	// Step 3: Confirm order as completed
	err = workflow.ExecuteActivity(ctx, UpdateOrderStatusActivity, input.OrderID, "completed").Get(ctx, nil)
	if err != nil {
		_ = workflow.ExecuteActivity(ctx, RefundPaymentActivity, input).Get(ctx, nil)
		_ = workflow.ExecuteActivity(ctx, ReleaseInventoryActivity, input).Get(ctx, nil)
		_ = workflow.ExecuteActivity(ctx, UpdateOrderStatusActivity, input.OrderID, "rejected").Get(ctx, nil)
		return fmt.Errorf("confirm order failed: %w", err)
	}

	return nil
}

func UpdateOrderStatusActivity(ctx context.Context, orderID string, status string) error {
	activity.GetLogger(ctx).Info("Updating order status", "orderID", orderID, "status", status)
	body := UpdateOrderStatusRequest{Status: status}
	url := fmt.Sprintf("%s/api/orders/%s/status", ordersServiceURL, orderID)
	return callService(ctx, http.MethodPatch, url, body)
}

func ReserveInventoryActivity(ctx context.Context, input OrderWorkflowInput) error {
	activity.GetLogger(ctx).Info("Reserving inventory", "productID", input.ProductID)
	body := ReserveInventoryRequest{OrderID: input.OrderID, ProductID: input.ProductID, Quantity: input.Quantity}
	return callService(ctx, http.MethodPost, inventoryServiceURL+"/api/inventory/reserve", body)
}

func ReleaseInventoryActivity(ctx context.Context, input OrderWorkflowInput) error {
	activity.GetLogger(ctx).Info("Releasing inventory (compensate)", "productID", input.ProductID)
	body := ReleaseInventoryRequest{OrderID: input.OrderID, ProductID: input.ProductID, Quantity: input.Quantity}
	return callService(ctx, http.MethodPost, inventoryServiceURL+"/api/inventory/release", body)
}

func ProcessPaymentActivity(ctx context.Context, input OrderWorkflowInput) error {
	activity.GetLogger(ctx).Info("Processing payment", "orderID", input.OrderID)
	body := ProcessPaymentRequest{OrderID: input.OrderID, UserID: input.UserID, Amount: input.Amount}
	return callService(ctx, http.MethodPost, paymentsServiceURL+"/api/payments/pay", body)
}

func RefundPaymentActivity(ctx context.Context, input OrderWorkflowInput) error {
	activity.GetLogger(ctx).Info("Refunding payment (compensate)", "orderID", input.OrderID)
	body := RefundPaymentRequest{OrderID: input.OrderID, UserID: input.UserID, Amount: input.Amount}
	return callService(ctx, http.MethodPost, paymentsServiceURL+"/api/payments/refund", body)
}

func callService(ctx context.Context, method, url string, body interface{}) error {
	tracer := otel.Tracer("worker-service")
	ctx, span := tracer.Start(ctx, fmt.Sprintf("%s %s", method, url))
	defer span.End()
	span.SetAttributes(attribute.String("http.url", url))

	data, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	otel.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(req.Header))

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("request to %s failed: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("request to %s returned status %d: %s", url, resp.StatusCode, string(respBody))
	}
	return nil
}
