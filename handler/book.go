package handler

import (
	"errors"
	"net/http"
	"pg002/dto"
	"pg002/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

type BookHandler struct{ books *service.BookService }

func NewBookHandler(books *service.BookService) *BookHandler {
	return &BookHandler{books: books}
}

type CreateBookRequest struct {
	Name   string `json:"name" binding:"required"`
	Remark string `json:"remark"`
}

func (h *BookHandler) Create(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		return
	}
	var req CreateBookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Message: "请求参数错误"})
		return
	}
	book, err := h.books.Create(c.Request.Context(), user.ID, req.Name, req.Remark)
	if err != nil {
		bookWriteError(c, err)
		return
	}
	c.JSON(http.StatusCreated, book)
}

func bookWriteError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidBookName):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Message: err.Error()})
	case errors.Is(err, service.ErrBookExists), errors.Is(err, service.ErrLastBook), errors.Is(err, service.ErrBookNotEmpty):
		c.JSON(http.StatusConflict, dto.ErrorResponse{Message: err.Error()})
	case errors.Is(err, service.ErrBookNotFound):
		c.JSON(http.StatusNotFound, dto.ErrorResponse{Message: err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Message: "账本操作失败"})
	}
}

func (h *BookHandler) Delete(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, strconv.IntSize)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Message: "请求参数错误"})
		return
	}
	if err := h.books.Delete(c.Request.Context(), user.ID, uint(id)); err != nil {
		bookWriteError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *BookHandler) Rename(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, strconv.IntSize)
	var req struct {
		Name string `json:"name" binding:"required"`
	}
	if err != nil || id == 0 || c.ShouldBindJSON(&req) != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Message: "请求参数错误"})
		return
	}
	if err := h.books.Rename(c.Request.Context(), user.ID, uint(id), req.Name); err != nil {
		bookWriteError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *BookHandler) List(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		return
	}
	books, err := h.books.List(c.Request.Context(), user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Message: "查询账本失败"})
		return
	}
	c.JSON(http.StatusOK, books)
}
