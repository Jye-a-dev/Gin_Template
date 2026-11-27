package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/your-org/gin_template/internal/common/utils"
	"github.com/your-org/gin_template/internal/modules/example/dto"
	"github.com/your-org/gin_template/internal/modules/example/services"
)

// ExampleController handles HTTP requests for example resources.
type ExampleController struct {
	service services.ExampleService
}

// NewExampleController creates a new ExampleController.
func NewExampleController(service services.ExampleService) *ExampleController {
	return &ExampleController{service: service}
}

// List returns all examples.
//
//	@Summary		List examples
//	@Description	Retrieve all example resources
//	@Tags			Examples
//	@Produce		json
//	@Success		200	{object}	utils.APIResponse{data=[]dto.ExampleResponse}
//	@Failure		500	{object}	utils.ErrorResponse
//	@Router			/examples [get]
func (ctrl *ExampleController) List(c *gin.Context) {
	items, err := ctrl.service.List(c.Request.Context())
	if err != nil {
		_ = c.Error(err)
		return
	}

	utils.Success(c, http.StatusOK, dto.ToExampleResponseList(items), "Examples retrieved successfully")
}

// GetByID returns a single example by ID.
//
//	@Summary		Get example by ID
//	@Description	Retrieve a single example resource by its ID
//	@Tags			Examples
//	@Produce		json
//	@Param			id	path		string	true	"Example ID"
//	@Success		200	{object}	utils.APIResponse{data=dto.ExampleResponse}
//	@Failure		404	{object}	utils.ErrorResponse
//	@Router			/examples/{id} [get]
func (ctrl *ExampleController) GetByID(c *gin.Context) {
	item, err := ctrl.service.GetByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		_ = c.Error(err)
		return
	}

	utils.Success(c, http.StatusOK, dto.ToExampleResponse(*item), "Example retrieved successfully")
}

// Create creates a new example.
//
//	@Summary		Create example
//	@Description	Create a new example resource
//	@Tags			Examples
//	@Accept			json
//	@Produce		json
//	@Param			payload	body		dto.CreateExampleRequest	true	"Create Example Payload"
//	@Success		201		{object}	utils.APIResponse{data=dto.ExampleResponse}
//	@Failure		400		{object}	utils.ErrorResponse
//	@Router			/examples [post]
func (ctrl *ExampleController) Create(c *gin.Context) {
	var req dto.CreateExampleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(err)
		return
	}

	item, err := ctrl.service.Create(c.Request.Context(), req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	utils.Success(c, http.StatusCreated, dto.ToExampleResponse(*item), "Example created successfully")
}

// Update partially updates an existing example.
//
//	@Summary		Update example
//	@Description	Update an existing example resource by ID
//	@Tags			Examples
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string						true	"Example ID"
//	@Param			payload	body		dto.UpdateExampleRequest	true	"Update Example Payload"
//	@Success		200		{object}	utils.APIResponse{data=dto.ExampleResponse}
//	@Failure		400		{object}	utils.ErrorResponse
//	@Failure		404		{object}	utils.ErrorResponse
//	@Router			/examples/{id} [patch]
func (ctrl *ExampleController) Update(c *gin.Context) {
	var req dto.UpdateExampleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(err)
		return
	}

	item, err := ctrl.service.Update(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	utils.Success(c, http.StatusOK, dto.ToExampleResponse(*item), "Example updated successfully")
}

// Delete removes an example by ID.
//
//	@Summary		Delete example
//	@Description	Delete an example resource by ID
//	@Tags			Examples
//	@Produce		json
//	@Param			id	path		string	true	"Example ID"
//	@Success		200	{object}	utils.APIResponse
//	@Failure		404	{object}	utils.ErrorResponse
//	@Router			/examples/{id} [delete]
func (ctrl *ExampleController) Delete(c *gin.Context) {
	if err := ctrl.service.Delete(c.Request.Context(), c.Param("id")); err != nil {
		_ = c.Error(err)
		return
	}

	utils.Success(c, http.StatusOK, nil, "Example deleted successfully")
}
