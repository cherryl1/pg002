package dto

// TODO: 定义多个接口共用的错误响应结构。
type ErrorResponse struct {
	Message string `json:"message"`
}
