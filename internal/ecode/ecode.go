package ecode

// Code 表示一个业务错误码
type ECode struct {
	Code    int
	Message string
}

// 构造函数
func NewEcode(code int, message string) ECode {
	return ECode{Code: code, Message: message}
}

// 实现 error 接口，方便直接返回 error
func (e ECode) Error() string {
	return e.Message
}
