package handler

import (
	"net/http"
	"pg002/dto"
	"pg002/service"

	"github.com/gin-gonic/gin"
)

type UserHandler struct{ users *service.UserService }

func NewUserHandler(users *service.UserService) *UserHandler {
	return &UserHandler{users: users}
}

// TODO: 编写 Register 方法，负责绑定参数、调用服务和返回 HTTP 响应。
func (h *UserHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Message: "请求参数错误",
		})
		return
	}
	user, err := h.users.Register(
		c.Request.Context(),
		req.Email,
		req.Nickname,
		req.Password,
	)
	if err != nil {
		//c.JSON不会自动结束函数
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Message: "注册失败",
		})
		return
	}
	c.JSON(http.StatusCreated, RegisterResponse{
		ID:       user.ID,
		Nickname: user.Nickname,
		Email:    user.Email,
	})
}
