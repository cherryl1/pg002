package handler

import (
	"net/http"
	"pg002/dto"
	"pg002/service"

	"github.com/gin-gonic/gin"
)

type CategoryHandler struct{ categories *service.CategoryService }

func NewCategoryHandler(categories *service.CategoryService) *CategoryHandler {
	return &CategoryHandler{categories: categories}
}

func (h *CategoryHandler) List(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		return
	}
	categories, err := h.categories.List(c.Request.Context(), user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Message: "查询分类失败"})
		return
	}
	c.JSON(http.StatusOK, categories)
}
