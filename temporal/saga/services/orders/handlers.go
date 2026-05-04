package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"
	"go.temporal.io/sdk/client"
)

type Handler struct {
	temporalClient client.Client
	repo           *Repository
}

func NewHandler(tc client.Client, repo *Repository) *Handler {
	return &Handler{temporalClient: tc, repo: repo}
}

// POST /api/orders — public endpoint, validates and fires workflow async
func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	ctx := otel.GetTextMapPropagator().Extract(r.Context(), propagation.HeaderCarrier(r.Header))
	tracer := otel.Tracer("orders-service")
	ctx, span := tracer.Start(ctx, "POST /api/orders")
	defer span.End()

	var req CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		span.RecordError(err)
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.Amount == 0 || req.UserID == "" || req.ProductID == "" || req.Quantity == 0 {
		http.Error(w, "missing required fields: user_id, product_id, amount, quantity", http.StatusBadRequest)
		return
	}

	orderID := newOrderID()
	span.SetAttributes(
		attribute.String("order.id", orderID),
		attribute.String("order.user_id", req.UserID),
		attribute.String("order.product_id", req.ProductID),
		attribute.Int("order.quantity", req.Quantity),
		attribute.Int("order.amount", req.Amount),
	)

	// Persist order as pending before handing off to worker
	if err := h.repo.CreateOrder(orderID, req.UserID, req.ProductID, req.Amount); err != nil {
		span.RecordError(err)
		http.Error(w, "failed to create order", http.StatusInternalServerError)
		return
	}

	workflowOptions := client.StartWorkflowOptions{
		ID:        fmt.Sprintf("order-%s", orderID),
		TaskQueue: taskQueue,
	}

	// Inject trace context so worker can continue the trace
	header := map[string][]byte{}
	otel.GetTextMapPropagator().Inject(ctx, otelTemporalCarrier(header))

	we, err := h.temporalClient.ExecuteWorkflow(ctx, workflowOptions, "OrderSagaWorkflow", OrderWorkflowInput{
		OrderID:   orderID,
		UserID:    req.UserID,
		ProductID: req.ProductID,
		Quantity:  req.Quantity,
		Amount:    req.Amount,
	})
	if err != nil {
		span.RecordError(err)
		log.Printf("Failed to start workflow: %v", err)
		// Mark order as rejected since workflow couldn't start
		_ = h.repo.UpdateOrderStatus(orderID, "rejected")
		http.Error(w, "failed to process order", http.StatusInternalServerError)
		return
	}

	log.Printf("Workflow started: workflowID=%s runID=%s", we.GetID(), we.GetRunID())

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"order_id": orderID,
		"status":   "pending",
	})
}

// PATCH /api/orders/{id}/status — internal endpoint called by worker
func (h *Handler) UpdateOrderStatus(w http.ResponseWriter, r *http.Request) {
	orderID := r.PathValue("id")
	if orderID == "" {
		http.Error(w, "missing order id", http.StatusBadRequest)
		return
	}

	var req UpdateOrderStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.Status == "" {
		http.Error(w, "missing status", http.StatusBadRequest)
		return
	}

	if err := h.repo.UpdateOrderStatus(orderID, req.Status); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": req.Status})
}

// otelTemporalCarrier adapts map[string][]byte for OTel propagation injection
type otelTemporalCarrier map[string][]byte

func (c otelTemporalCarrier) Get(key string) string        { return string(c[key]) }
func (c otelTemporalCarrier) Set(key string, value string) { c[key] = []byte(value) }
func (c otelTemporalCarrier) Keys() []string {
	keys := make([]string, 0, len(c))
	for k := range c {
		keys = append(keys, k)
	}
	return keys
}
