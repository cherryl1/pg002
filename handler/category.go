package handler

import (
	"errors"
	"net/http"
	"strconv"

	"pg002/dto"
	"pg002/repository"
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

type CreateCategoryRequest struct {
	Name string `json:"name" binding:"required"`
	Type int    `json:"type" binding:"required"`
}

func (h *CategoryHandler) Create(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		return
	}
	var req CreateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Message: "请求参数错误"})
		return
	}
	category, err := h.categories.Create(c.Request.Context(), user.ID, req.Name, req.Type)
	if err != nil {
		categoryWriteError(c, err)
		return
	}
	c.JSON(http.StatusCreated, category)
}

func categoryIDs(c *gin.Context) (uint, uint, bool) {
	user, ok := currentUser(c)
	if !ok {
		return 0, 0, false
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, strconv.IntSize)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Message: "分类编号无效"})
		return 0, 0, false
	}
	return user.ID, uint(id), true
}

func (h *CategoryHandler) Rename(c *gin.Context) {
	userID, categoryID, ok := categoryIDs(c)
	if !ok {
		return
	}
	var req struct {
		Name string `json:"name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Message: "请求参数错误"})
		return
	}
	if err := h.categories.Rename(c.Request.Context(), userID, categoryID, req.Name); err != nil {
		categoryWriteError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *CategoryHandler) Delete(c *gin.Context) {
	userID, categoryID, ok := categoryIDs(c)
	if !ok {
		return
	}
	if err := h.categories.Delete(c.Request.Context(), userID, categoryID); err != nil {
		categoryWriteError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func categoryWriteError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidCategoryName), errors.Is(err, service.ErrInvalidBillType):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Message: err.Error()})
	case errors.Is(err, service.ErrCategoryNotFound):
		c.JSON(http.StatusNotFound, dto.ErrorResponse{Message: err.Error()})
	case errors.Is(err, service.ErrCategoryExists), errors.Is(err, repository.ErrCategoryNotEmpty):
		c.JSON(http.StatusConflict, dto.ErrorResponse{Message: err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Message: "分类操作失败"})
	}
}
