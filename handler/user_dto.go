package handler

// TODO: 定义注册请求和响应结构。不要在响应中返回密码或密码哈希。
/*
{
	"email":"text@example.com",
	"password":"123456789",
	"nickname":"小明"
}
*/
type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	Nickname string `json:"nickname" binding:"required,max=20"`
}

type RegisterResponse struct {
	ID       uint   `json:"id"`
	Email    string `json:"email"`
	Nickname string `json:"nickname"`
}
