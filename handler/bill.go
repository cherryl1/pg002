package handler

import (
	"errors"
	"math"
	"net/http"
	"strconv"

	"pg002/dto"
	"pg002/model"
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

// BillListQuery 用于 GET /books/:id/bills 的分页、筛选和排序，金额单位为分。
type BillListQuery struct {
	Page       int    `form:"page,default=1" binding:"min=1"`
	PageSize   int    `form:"page_size,default=10" binding:"min=1,max=100"`
	Type       int    `form:"type" binding:"oneof=0 1 2"`
	CategoryID uint   `form:"category_id"`
	StartDate  string `form:"start_date" binding:"omitempty,datetime=2006-01-02"`
	EndDate    string `form:"end_date" binding:"omitempty,datetime=2006-01-02"`
	MinAmount  *int64 `form:"min_amount" binding:"omitempty,min=0"`
	MaxAmount  *int64 `form:"max_amount" binding:"omitempty,min=0"`
	Keyword    string `form:"keyword"`
	Sort       string `form:"sort,default=date" binding:"oneof=date amount"`
	Order      string `form:"order,default=desc" binding:"oneof=asc desc"`
}

type BillListResponse struct {
	Items    []model.Bill `json:"items"`
	Total    int64        `json:"total"`
	Page     int          `json:"page"`
	PageSize int          `json:"page_size"`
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
	var q BillListQuery
	// 先校验页码和每页条数，再确认计算 offset 时不会溢出。
	if err := c.ShouldBindQuery(&q); err != nil || q.Page-1 > math.MaxInt/q.PageSize {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Message: "账单查询参数错误"})
		return
	}
	if q.EndDate != "" && q.StartDate > q.EndDate {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Message: "开始日期不能晚于结束日期"})
		return
	}
	if q.MinAmount != nil && q.MaxAmount != nil && *q.MinAmount > *q.MaxAmount {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Message: "最低金额不能大于最高金额"})
		return
	}
	bills, total, err := h.bills.List(c.Request.Context(), user.ID, uint(bookID), model.BillQuery(q))
	if err != nil {
		billWriteError(c, err)
		return
	}
	c.JSON(http.StatusOK, BillListResponse{
		Items: bills, Total: total, Page: q.Page, PageSize: q.PageSize,
	})
}

func statisticsIDs(c *gin.Context) (uint, uint, bool) {
	user, ok := currentUser(c)
	if !ok {
		return 0, 0, false
	}
	bookID, err := strconv.ParseUint(c.Param("id"), 10, strconv.IntSize)
	if err != nil || bookID == 0 {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Message: "账本编号无效"})
		return 0, 0, false
	}
	return user.ID, uint(bookID), true
}

func (h *BillHandler) MonthlyStatistics(c *gin.Context) {
	userID, bookID, ok := statisticsIDs(c)
	if !ok {
		return
	}
	stats, err := h.bills.MonthlyStatistics(c.Request.Context(), userID, bookID, c.Query("month"))
	if err != nil {
		billWriteError(c, err)
		return
	}
	c.JSON(http.StatusOK, stats)
}

func (h *BillHandler) CategoryStatistics(c *gin.Context) {
	userID, bookID, ok := statisticsIDs(c)
	if !ok {
		return
	}
	stats, err := h.bills.CategoryStatistics(c.Request.Context(), userID, bookID, c.Query("month"))
	if err != nil {
		billWriteError(c, err)
		return
	}
	c.JSON(http.StatusOK, stats)
}

func (h *BillHandler) TrendStatistics(c *gin.Context) {
	userID, bookID, ok := statisticsIDs(c)
	if !ok {
		return
	}
	months, err := strconv.Atoi(c.DefaultQuery("range", "6"))
	if err != nil {
		billWriteError(c, service.ErrInvalidTrendRange)
		return
	}
	points, err := h.bills.TrendStatistics(c.Request.Context(), userID, bookID, c.Query("month"), months)
	if err != nil {
		billWriteError(c, err)
		return
	}
	c.JSON(http.StatusOK, points)
}

func billWriteError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidAmount), errors.Is(err, service.ErrInvalidBillType),
		errors.Is(err, service.ErrInvalidDate), errors.Is(err, service.ErrInvalidTrendRange),
		errors.Is(err, service.ErrCategoryTypeMismatch):
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Message: err.Error()})
	case errors.Is(err, service.ErrBookNotFound), errors.Is(err, service.ErrCategoryNotFound),
		errors.Is(err, service.ErrBillNotFound):
		c.JSON(http.StatusNotFound, dto.ErrorResponse{Message: err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Message: "账单操作失败"})
	}
}
