package ecode

// 通用（系统级）错误码定义
var (
	Success = NewEcode(0, "请求成功")
	// 4000以上
	Failed       = NewEcode(4000, "请求失败")
	InvalidParam = NewEcode(4001, "参数有误")
	Unauthorized = NewEcode(4002, "无权访问")  // AccessToken过期
	ReLogin      = NewEcode(4003, "请重新登录") // RefreshToken过期
	// 5000以上
	InternalError = NewEcode(5000, "服务器繁忙, 请稍后再试")
)
