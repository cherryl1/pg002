package handler

import (
	"errors"
	"net/http"
	"strconv"

	"pg002/dto"
	"pg002/service"

	"github.com/gin-gonic/gin"
)

type BillHandler struct{ bills *service.BillService }

func NewBillHandler(bills *service.BillService) *BillHandler {
	return &BillHandler{bills: bills}
}

type BillRequest struct {
	BookID     uint   `json:"book_id" binding:"required"`
	CategoryID uint   `json:"category_id" binding:"required"`
	Type       int    `json:"type" binding:"required"`
	Amount     int64  `json:"amount" binding:"required"`
	Date       string `json:"date" binding:"required"`
	Remark     string `json:"remark"`
}

func (h *BillHandler) Create(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		return
	}
	var req BillRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Message: "请求参数错误"})
		return
	}
	bill, err := h.bills.Create(c.Request.Context(), user.ID, service.BillInput(req))
	if err != nil {
		billWriteError(c, err)
		return
	}
	c.JSON(http.StatusCreated, bill)
}

func (h *BillHandler) Update(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, strconv.IntSize)
	var req BillRequest
	if err != nil || id == 0 || c.ShouldBindJSON(&req) != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Message: "请求参数错误"})
		return
	}
	if err := h.bills.Update(c.Request.Context(), user.ID, uint(id), service.BillInput(req)); err != nil {
		billWriteError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *BillHandler) Delete(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, strconv.IntSize)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Message: "账单编号无效"})
		return
	}
	if err := h.bills.Delete(c.Request.Context(), user.ID, uint(id)); err != nil {
		billWriteError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *BillHandler) List(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		return
	}
	bookID, err := strconv.ParseUint(c.Param("id"), 10, strconv.IntSize)
	if err != nil || bookID == 0 {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Message: "账本编号无效"})
		return
	}
	bills, err := h.bills.List(c.Request.Context(), user.ID, uint(bookID))
	if err != nil {
		billWriteError(c, err)
		return
	}
	c.JSON(http.StatusOK, bills)
}

func billWriteError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidAmount), errors.Is(err, service.ErrInvalidBillType),
		errors.Is(err, service.ErrInvalidDate), errors.Is(err, service.ErrCategoryTypeMismatch):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Message: err.Error()})
	case errors.Is(err, service.ErrBookNotFound), errors.Is(err, service.ErrCategoryNotFound),
		errors.Is(err, service.ErrBillNotFound):
		c.JSON(http.StatusNotFound, dto.ErrorResponse{Message: err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Message: "账单操作失败"})
	}
}
