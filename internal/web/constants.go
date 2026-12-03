package web

// Response and authentication constants, kept identical to the Java project.
const (
	ResultOKCode    = 0
	ResultErrorCode = 1

	ResultOKMsg    = "操作成功"
	ResultErrorMsg = "操作失败"

	UnauthorizedCode    = 403
	UnauthorizedMsg     = "没有访问权限"
	UnauthenticatedCode = 401
	UnauthenticatedMsg  = "请先登录"
	TokenExpiredCode    = 401
	TokenExpiredMsg     = "登录已过期"
	BadCredentialsCode  = 401
	BadCredentialsMsg   = "请退出重新登录"

	OrderAscValue  = "asc"
	OrderDescValue = "desc"

	TokenHeaderName   = "Authorization"
	TokenParamName    = "access_token"
	TokenType         = "Bearer"
	TGTokenHeaderName = "Token"
	TGTokenParamName  = "tg_access_token"

	BindCode    = "002"
	LoginCode   = "003"
	VoucherCode = "004"
)
