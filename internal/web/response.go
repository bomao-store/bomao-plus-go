package web

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Write sends the legacy ApiResult envelope. Business failures intentionally
// use HTTP 200, matching Spring's GlobalExceptionHandler.
func Write(c *gin.Context, result Result) {
	c.JSON(http.StatusOK, result)
}

func WriteOK(c *gin.Context, data any) {
	Write(c, OK(data))
}

func WriteOKMessage(c *gin.Context, message string, data any) {
	Write(c, OKMsg(message, data))
}

func WriteFail(c *gin.Context, message string) {
	Write(c, Fail(message))
}

// RespondError translates a handler/service error into the Java-compatible
// body. Unknown errors are logged and returned as code=1/message=操作失败.
func RespondError(c *gin.Context, err error) {
	if err == nil {
		Write(c, OK(nil))
		return
	}
	if be, ok := AsBusiness(err); ok {
		Write(c, Result{Code: be.Code, Message: be.Message})
		return
	}
	if errors.Is(err, ErrMethodNotAllowed) {
		Write(c, Result{Code: ResultErrorCode, Message: "请求方式不正确", Error: err.Error()})
		return
	}
	slog.Error("request failed", "path", c.FullPath(), "error", err)
	Write(c, Result{Code: ResultErrorCode, Message: ResultErrorMsg, Error: err.Error()})
}

// ErrMethodNotAllowed is used by NoMethod.
var ErrMethodNotAllowed = errors.New("request method not supported")

// RequireUserID returns the administrator id or a 401 business error. Member
// tokens do not satisfy it, matching BaseController#requireLoginUserId.
func RequireUserID(c *gin.Context) (int, error) {
	u := CurrentUser(c)
	if u == nil {
		return 0, NewBusinessCode(UnauthenticatedCode, UnauthenticatedMsg)
	}
	return u.UserId, nil
}

// RequireMemberID returns the member id or a 401 business error.
func RequireMemberID(c *gin.Context) (int, error) {
	m := CurrentMember(c)
	if m == nil {
		return 0, NewBusinessCode(UnauthenticatedCode, UnauthenticatedMsg)
	}
	return m.Id, nil
}
