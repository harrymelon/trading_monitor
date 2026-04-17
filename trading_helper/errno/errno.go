// Package errno 错误码 & 错误信息设定
package errno

const (
	// ErrSuccess 成功
	ErrSuccess = 0
	// ErrInvalidParam 非法参数
	ErrInvalidParam = 10002
	// ErrHttpFail http调用失败
	ErrHttpFail = 10003
	// ErrMysqlOPFail Mysql操作失败
	ErrMysqlOPFail = 10004
	// ErrRedisOPFail redis操作失败
	ErrRedisOPFail = 10005
	// ErrInvalidSign 无效的接口签名
	ErrInvalidSign = 10006
	// ErrNotLogin 未登陆
	ErrNotLogin = 10008
	// ErrNotFound 未查询到内容
	ErrNotFound = 10009
	// ErrNotAuth 未授权
	ErrNotAuth = 10010
	// ErrRecordExist 记录已存在
	ErrRecordExist = 10011
	// ErrInternal 内部错误
	ErrInternal = 10012
	// ErrInvalidUser 无效的用户
	ErrInvalidUser = 10013
	// ErrParametersTooLong 参数过长
	ErrParametersTooLong = 10014
	// ErrServiceDisabled 服务禁用
	ErrServiceDisabled = 10015
	// ErrFrequentRequest 请求太频繁
	ErrFrequentRequest = 10016
	// ErrBodyMustBeJSON 正文数据必须是 JSON 格式
	ErrBodyMustBeJSON = 10017
	// ErrInvalidToken 无效的token
	ErrInvalidToken = 10018
	// ErrTokenExpired 登录token已过期
	ErrTokenExpired = 10019
	// ErrGenToken 生成token失败
	ErrGenToken = 10020
)

const ()
