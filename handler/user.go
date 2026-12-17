package handler

import "pg002/service"

type UserHandler struct{ users *service.UserService }

func NewUserHandler(users *service.UserService) *UserHandler {
	return &UserHandler{users: users}
}

// TODO: 编写 Register 方法，负责绑定参数、调用服务和返回 HTTP 响应。
