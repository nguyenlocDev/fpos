package handler

import (
	"net/http"
	"strconv"

	"pos/internal/transport/http/apierror"
	"pos/internal/usecase"

	"github.com/gin-gonic/gin"
)

type InventoryHandler struct {
	usecase *usecase.InventoryUsecase
}

func NewInventoryHandler(uc *usecase.InventoryUsecase) *InventoryHandler {
	return &InventoryHandler{usecase: uc}
}

func (h *InventoryHandler) GetByProductID(c *gin.Context) {
	productID, err := strconv.ParseInt(c.Param("productId"), 10, 64)
	if err != nil {
		apierror.Respond(c, apierror.New(http.StatusBadRequest, "bad_request", "invalid product id"))
		return
	}

	inv, err := h.usecase.GetByProductID(c.Request.Context(), productID)
	if err != nil {
		apierror.Respond(c, apierror.New(http.StatusNotFound, "not_found", err.Error()))
		return
	}
	c.JSON(http.StatusOK, inv)
}

func (h *InventoryHandler) Adjust(c *gin.Context) {
	productID, err := strconv.ParseInt(c.Param("productId"), 10, 64)
	if err != nil {
		apierror.Respond(c, apierror.New(http.StatusBadRequest, "bad_request", "invalid product id"))
		return
	}

	var payload struct {
		Delta int64 `json:"delta"`
	}
	if err := c.ShouldBindJSON(&payload); err != nil {
		apierror.Respond(c, apierror.New(http.StatusBadRequest, "bad_request", err.Error()))
		return
	}

	if err := h.usecase.Adjust(c.Request.Context(), productID, payload.Delta); err != nil {
		apierror.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "adjusted"})
}
