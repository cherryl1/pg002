package handler

import (
	"errors"
	"net/http"
	"pg002/dto"
	"pg002/model"
	"pg002/service"

	"github.com/gin-gonic/gin"
)

type UserHandler struct{ users *service.UserService }

func NewUserHandler(users *service.UserService) *UserHandler {
	return &UserHandler{users: users}
}

func (h *UserHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil || len(req.Password) > 72 {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Message: "请求参数错误",
		})
		return
	}
	user, err := h.users.Register(
		c.Request.Context(),
		req.Email,
		req.Password,
		req.Nickname,
	)
	if err != nil {
		if errors.Is(err, service.ErrEmailExists) {
			c.JSON(http.StatusConflict, dto.ErrorResponse{Message: "邮箱已注册"})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Message: "注册失败",
		})
		return
	}
	c.JSON(http.StatusCreated, UserResponse{
		ID:       user.ID,
		Email:    user.Email,
		Nickname: user.Nickname,
	})
}

func (h *UserHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Message: "请求参数错误"})
		return
	}
	user, token, err := h.users.Login(c.Request.Context(), req.Email, req.Password)
	if errors.Is(err, service.ErrInvalidCredentials) {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Message: "邮箱或密码错误"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Message: "登录失败"})
		return
	}
	http.SetCookie(c.Writer, &http.Cookie{Name: "session", Value: token, Path: "/api/v1", MaxAge: int(service.SessionLifetime.Seconds()), HttpOnly: true, Secure: c.Request.TLS != nil, SameSite: http.SameSiteLaxMode})
	c.JSON(http.StatusOK, UserResponse{ID: user.ID, Email: user.Email, Nickname: user.Nickname})
}

// 获取当前登录用户信息
func (h *UserHandler) Me(c *gin.Context) {
	me, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Message: "请先登录"})
		return
	}
	//Go类型断言
	user, ok := me.(*model.User)
	if !ok {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Message: "服务器错误"})
		return
	}
	if user == nil {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Message: "请先登录"})
		return
	}
	c.JSON(http.StatusOK, UserResponse{ID: user.ID, Email: user.Email, Nickname: user.Nickname})
}
