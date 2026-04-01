package main

import (
	"encoding/json"
	"net/http"

	orderspb "github.com/mabdullahsari/grpc-otel-mesh/services/gateway/proto/orders"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type handler struct {
	orderClient orderspb.OrderServiceClient
}

func newHandler(orderClient orderspb.OrderServiceClient) *handler {
	return &handler{orderClient: orderClient}
}

func (h *handler) register(mux *http.ServeMux) {
	mux.HandleFunc("POST /orders", h.createOrder)
	mux.HandleFunc("GET /orders/{id}", h.getOrder)
}

func (h *handler) createOrder(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UserID   string `json:"user_id"`
		ItemID   string `json:"item_id"`
		Quantity int32  `json:"quantity"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	resp, err := h.orderClient.CreateOrder(r.Context(), &orderspb.CreateOrderRequest{
		UserId:   req.UserID,
		ItemId:   req.ItemID,
		Quantity: req.Quantity,
	})
	if err != nil {
		writeGRPCError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, resp)
}

func (h *handler) getOrder(w http.ResponseWriter, r *http.Request) {
	// Go 1.22 ServeMux supports {id} path parameters natively; no router library needed.
	orderID := r.PathValue("id")

	resp, err := h.orderClient.GetOrder(r.Context(), &orderspb.GetOrderRequest{
		OrderId: orderID,
	})
	if err != nil {
		writeGRPCError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

func writeGRPCError(w http.ResponseWriter, err error) {
	st, _ := status.FromError(err)
	switch st.Code() {
	case codes.NotFound:
		writeError(w, http.StatusNotFound, st.Message())
	case codes.InvalidArgument:
		writeError(w, http.StatusBadRequest, st.Message())
	case codes.FailedPrecondition:
		writeError(w, http.StatusUnprocessableEntity, st.Message())
	default:
		writeError(w, http.StatusInternalServerError, st.Message())
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}
