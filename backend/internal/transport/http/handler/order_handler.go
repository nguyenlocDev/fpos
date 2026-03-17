package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"pos/internal/domain/entities"
	"pos/internal/transport/http/apierror"
	"pos/internal/usecase"
)

type OrderHandler struct {
	usecase *usecase.OrderUsecase
}

func NewOrderHandler(uc *usecase.OrderUsecase) *OrderHandler {
	return &OrderHandler{usecase: uc}
}

type CreateOrderRequest struct {
	Code  string               `json:"code"`
	Items []entities.OrderItem `json:"items"`
}

func (h *OrderHandler) Create(c *gin.Context) {
	var req CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierror.Respond(c, apierror.New(http.StatusBadRequest, "bad_request", err.Error()))
		return
	}

	var total int64
	for _, item := range req.Items {
		total += item.Price * item.Quantity
	}

	order := &entities.Order{Code: req.Code, Status: entities.OrderStatusPending, Total: total, CreatedBy: 1}
	id, err := h.usecase.Create(c.Request.Context(), order, req.Items)
	if err != nil {
		apierror.Respond(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"id": id})
}

func (h *OrderHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		apierror.Respond(c, apierror.New(http.StatusBadRequest, "bad_request", "invalid id"))
		return
	}

	order, items, err := h.usecase.GetByID(c.Request.Context(), id)
	if err != nil {
		apierror.Respond(c, apierror.New(http.StatusNotFound, "not_found", err.Error()))
		return
	}

	c.JSON(http.StatusOK, gin.H{"order": order, "items": items})
}
