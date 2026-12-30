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
		if errors.Is(err, service.ErrInvalidNickname) {
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{Message: err.Error()})
			return
		}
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
	setSessionCookie(c, token, int(service.SessionLifetime.Seconds()))
	c.JSON(http.StatusOK, UserResponse{ID: user.ID, Email: user.Email, Nickname: user.Nickname})
}

func setSessionCookie(c *gin.Context, token string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name: "session", Value: token, Path: "/api/v1", MaxAge: maxAge,
		HttpOnly: true, Secure: c.Request.TLS != nil, SameSite: http.SameSiteLaxMode,
	})
}

func (h *UserHandler) Logout(c *gin.Context) {
	token, err := c.Cookie("session")
	if err != nil || token == "" {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Message: "请先登录"})
		return
	}
	if err := h.users.Logout(c.Request.Context(), token); err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Message: "退出失败"})
		return
	}
	setSessionCookie(c, "", -1)
	c.Status(http.StatusNoContent)
}

// currentUser 复用 Auth 已经查出的用户，失败时由这里统一写响应。
func currentUser(c *gin.Context) (*model.User, bool) {
	value, exists := c.Get("user")
	user, ok := value.(*model.User)
	if exists && !ok {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Message: "服务器错误"})
		return nil, false
	}
	if user == nil {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Message: "请先登录"})
		return nil, false
	}
	return user, true
}

func (h *UserHandler) Me(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, UserResponse{ID: user.ID, Email: user.Email, Nickname: user.Nickname})
}

func (h *UserHandler) UpdateNickname(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		return
	}
	var req UpdateNicknameRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Message: "请求参数错误"})
		return
	}
	err := h.users.UpdateNickname(c.Request.Context(), user.ID, req.Nickname)
	if errors.Is(err, service.ErrInvalidNickname) {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Message: err.Error()})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Message: "修改昵称失败"})
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *UserHandler) ChangePassword(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		return
	}
	var req ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil || len(req.NewPassword) > 72 {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Message: "请求参数错误"})
		return
	}
	err := h.users.ChangePassword(c.Request.Context(), user, req.OldPassword, req.NewPassword)
	if errors.Is(err, service.ErrInvalidCredentials) {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Message: "原密码错误"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Message: "修改密码失败"})
		return
	}
	setSessionCookie(c, "", -1)
	c.Status(http.StatusNoContent)
}
