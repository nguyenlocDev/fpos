package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"pos/internal/domain/entities"
	"pos/internal/transport/http/apierror"
	"pos/internal/usecase"
)

type ProductHandler struct {
	usecase *usecase.ProductUsecase
}

func NewProductHandler(uc *usecase.ProductUsecase) *ProductHandler {
	return &ProductHandler{usecase: uc}
}

func (h *ProductHandler) List(c *gin.Context) {
	products, err := h.usecase.List(c.Request.Context())
	if err != nil {
		apierror.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, products)
}

func (h *ProductHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		apierror.Respond(c, apierror.New(http.StatusBadRequest, "bad_request", "invalid id"))
		return
	}
	product, err := h.usecase.GetByID(c.Request.Context(), id)
	if err != nil {
		apierror.Respond(c, apierror.New(http.StatusNotFound, "not_found", err.Error()))
		return
	}
	c.JSON(http.StatusOK, product)
}

func (h *ProductHandler) Create(c *gin.Context) {
	var product entities.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		apierror.Respond(c, apierror.New(http.StatusBadRequest, "bad_request", err.Error()))
		return
	}
	id, err := h.usecase.Create(c.Request.Context(), &product)
	if err != nil {
		apierror.Respond(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": id})
}

func (h *ProductHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		apierror.Respond(c, apierror.New(http.StatusBadRequest, "bad_request", "invalid id"))
		return
	}
	var product entities.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		apierror.Respond(c, apierror.New(http.StatusBadRequest, "bad_request", err.Error()))
		return
	}
	product.ID = id
	if err := h.usecase.Update(c.Request.Context(), &product); err != nil {
		apierror.Respond(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "updated"})
}
