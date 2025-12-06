package http

import (
	"net/http"
	"strconv"

	"github.com/Godthnw/crm-backend-go/internal/domain"
	"github.com/Godthnw/crm-backend-go/internal/usecase"

	"github.com/labstack/echo/v4"
)

type CustomerHandler struct {
	useCase *usecase.CustomerUseCase
}

func NewCustomerHandler(e *echo.Group, uc *usecase.CustomerUseCase) {
	handler := &CustomerHandler{useCase: uc}

	e.POST("/customers", handler.Create)
	e.GET("/customers/:id", handler.GetByID)
	e.GET("/customers", handler.List)
	e.PUT("/customers/:id", handler.Update)
	e.DELETE("/customers/:id", handler.Delete)
}

func (h *CustomerHandler) Create(c echo.Context) error {
	var customer domain.Customer
	if err := c.Bind(&customer); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}

	if err := h.useCase.CreateCustomer(&customer); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusCreated, customer)
}

func (h *CustomerHandler) GetByID(c echo.Context) error {
	id := c.Param("id")
	customer, err := h.useCase.GetCustomer(id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	if customer == nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Customer not found"})
	}

	return c.JSON(http.StatusOK, customer)
}

func (h *CustomerHandler) List(c echo.Context) error {
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	offset, _ := strconv.Atoi(c.QueryParam("offset"))

	if limit == 0 {
		limit = 10
	}

	customers, err := h.useCase.ListCustomers(limit, offset)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, customers)
}

func (h *CustomerHandler) Update(c echo.Context) error {
	id := c.Param("id")
	var customer domain.Customer
	if err := c.Bind(&customer); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}

	customer.ID = id
	if err := h.useCase.UpdateCustomer(&customer); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, customer)
}

func (h *CustomerHandler) Delete(c echo.Context) error {
	id := c.Param("id")
	if err := h.useCase.DeleteCustomer(id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Customer deleted successfully"})
}
