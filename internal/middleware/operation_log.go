package middleware

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/service"
	"bomaos-admin-api-go/internal/web"
)

// OperationLogOptions mirrors the @OperationLog annotation attributes.
type OperationLogOptions struct {
	Module      string
	Description string
	Comments    string
	Param       bool
	Result      bool
	JavaClass   string
	JavaMethod  string
}

const operationLogMaxLength = 1000

type captureWriter struct {
	gin.ResponseWriter
	buf bytes.Buffer
}

func (w *captureWriter) Write(data []byte) (int, error) {
	if w.buf.Len() < operationLogMaxLength*2 {
		w.buf.Write(data)
	}
	return w.ResponseWriter.Write(data)
}

func (w *captureWriter) WriteString(value string) (int, error) {
	if w.buf.Len() < operationLogMaxLength*2 {
		w.buf.WriteString(value)
	}
	return w.ResponseWriter.WriteString(value)
}

// OperationLog records an audit entry for the wrapped handler.
func OperationLog(svc *service.Service, opts OperationLogOptions) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		var bodyCopy []byte
		contentType := c.GetHeader("Content-Type")
		if strings.Contains(contentType, "application/json") {
			bodyCopy, _ = io.ReadAll(io.LimitReader(c.Request.Body, 1<<20))
			c.Request.Body = io.NopCloser(bytes.NewReader(bodyCopy))
		}
		writer := &captureWriter{ResponseWriter: c.Writer}
		c.Writer = writer
		defer func() {
			recovered := recover()
			c.Writer = writer.ResponseWriter
			record := buildOperationRecord(c, opts, start, bodyCopy, writer.buf.String(), recovered)
			svc.SaveOperationRecord(record)
			if recovered != nil {
				panic(recovered)
			}
		}()
		c.Next()
	}
}

func buildOperationRecord(c *gin.Context, opts OperationLogOptions, start time.Time,
	requestBody []byte, responseBody string, panicValue any) *model.OperationRecord {
	method := c.HandlerName()
	if opts.JavaClass != "" {
		method = opts.JavaClass + "." + opts.JavaMethod
	}
	record := &model.OperationRecord{
		SpendTime:     web.Ptr(time.Since(start).Milliseconds()),
		Url:           web.Ptr(c.Request.URL.RequestURI()),
		RequestMethod: web.Ptr(c.Request.Method),
		Method:        web.Ptr(method),
		Status:        web.Ptr(0),
		CreateTime:    model.Now(),
		UpdateTime:    model.Now(),
	}
	if user := web.CurrentUser(c); user != nil {
		record.UserId = web.Ptr(user.UserId)
		record.TenantId = user.TenantId
	} else if member := web.CurrentMember(c); member != nil {
		record.UserId = web.Ptr(member.Id)
		record.TenantId = member.TenantId
	}
	meta := web.Metadata(c)
	record.Os = web.Ptr(meta.OS)
	record.Device = web.Ptr(meta.Device)
	record.Browser = web.Ptr(meta.Browser)
	record.Ip = web.Ptr(meta.IP)
	if opts.Module != "" {
		record.Module = web.Ptr(opts.Module)
	}
	if opts.Description != "" {
		record.Description = web.Ptr(opts.Description)
	}
	if opts.Comments != "" {
		record.Comments = web.Ptr(opts.Comments)
	}
	if opts.Param {
		record.Params = web.Ptr(web.Substring(redactSensitive(collectParams(c, requestBody)), operationLogMaxLength))
	}
	if opts.Result && responseBody != "" {
		record.Result = web.Ptr(web.Substring(responseBody, operationLogMaxLength))
	}
	if panicValue != nil {
		record.Status = web.Ptr(1)
		record.Error = web.Ptr(web.Substring(fmt.Sprint(panicValue), operationLogMaxLength))
	} else if c.Writer.Status() >= http.StatusInternalServerError {
		record.Status = web.Ptr(1)
		record.Error = web.Ptr(fmt.Sprintf("http status %d", c.Writer.Status()))
	}
	return record
}

func redactSensitive(text string) string {
	if strings.TrimSpace(text) == "" {
		return text
	}
	var value any
	if err := json.Unmarshal([]byte(text), &value); err != nil {
		return text
	}
	redactValue(value)
	redacted, err := json.Marshal(value)
	if err != nil {
		return text
	}
	return string(redacted)
}

func redactValue(value any) {
	switch typed := value.(type) {
	case map[string]any:
		for key, child := range typed {
			if isSensitiveKey(key) {
				typed[key] = "***"
				continue
			}
			redactValue(child)
		}
	case []any:
		for _, child := range typed {
			redactValue(child)
		}
	}
}

func isSensitiveKey(key string) bool {
	normalized := strings.ToLower(strings.ReplaceAll(key, "_", ""))
	switch normalized {
	case "token", "accesstoken", "refreshtoken", "authorization", "tokenkey", "ordertokenkey":
		return true
	}
	for _, fragment := range []string{"password", "secret", "privatekey", "appkey", "aeskey", "sessionkey"} {
		if strings.Contains(normalized, fragment) {
			return true
		}
	}
	return false
}

func collectParams(c *gin.Context, requestBody []byte) string {
	query := map[string]string{}
	for key, values := range c.Request.URL.Query() {
		if len(values) > 0 {
			query[key] = values[0]
		}
	}
	if len(query) > 0 {
		if data, err := json.Marshal(query); err == nil {
			return string(data)
		}
	}
	if len(requestBody) > 0 {
		return string(requestBody)
	}
	if form := c.Request.PostForm; len(form) > 0 {
		values := map[string]string{}
		for key, items := range form {
			if len(items) > 0 {
				values[key] = items[0]
			}
		}
		if data, err := json.Marshal(values); err == nil {
			return string(data)
		}
	}
	return ""
}
