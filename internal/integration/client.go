package integration

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	ErrUpstreamProductDeleted     = errors.New("upstream product deleted")
	ErrUpstreamProductUnavailable = errors.New("upstream product unavailable")
	ErrUpstreamCancelNotAllowed   = errors.New("upstream order cannot be canceled")
)

// UpstreamHTTPError is returned for non-200 upstream responses.
type UpstreamHTTPError struct {
	Status  int
	Code    string
	Message string
	Body    string
}

func (e *UpstreamHTTPError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("upstream status %d (%s): %s", e.Status, e.Code, e.Message)
	}
	return fmt.Sprintf("upstream status %d: %s", e.Status, e.Body)
}

// Client is a dujiao-next protocol client for one upstream connection.
type Client struct {
	baseURL   string
	apiKey    string
	apiSecret string
	http      *http.Client
}

func NewClient(baseURL, apiKey, apiSecret string) *Client {
	return &Client{
		baseURL:   strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		apiKey:    strings.TrimSpace(apiKey),
		apiSecret: apiSecret,
		http:      &http.Client{Timeout: 30 * time.Second},
	}
}

// BaseURL exposes the normalized upstream origin.
func (c *Client) BaseURL() string { return c.baseURL }

func (c *Client) Ping(ctx context.Context) (*PingResult, error) {
	var result PingResult
	if err := c.do(ctx, http.MethodPost, "/api/v1/upstream/ping", nil, &result); err != nil {
		return nil, err
	}
	if !result.OK {
		if result.Message == "" {
			result.Message = "ping failed"
		}
		return nil, errors.New(result.Message)
	}
	return &result, nil
}

func (c *Client) ListCategories(ctx context.Context) (*CategoryListResult, error) {
	var result struct {
		OK         bool               `json:"ok"`
		Categories []UpstreamCategory `json:"categories"`
	}
	if err := c.do(ctx, http.MethodGet, "/api/v1/upstream/categories", nil, &result); err != nil {
		var httpErr *UpstreamHTTPError
		if errors.As(err, &httpErr) && httpErr.Status == http.StatusNotFound {
			return &CategoryListResult{Supported: false, Categories: []UpstreamCategory{}}, nil
		}
		return nil, err
	}
	return &CategoryListResult{Supported: true, Categories: result.Categories}, nil
}

func (c *Client) ListProducts(ctx context.Context, page, pageSize int, updatedAfter *time.Time, includeInactive bool) (*ProductListResult, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 200 {
		pageSize = 50
	}
	path := fmt.Sprintf("/api/v1/upstream/products?page=%d&page_size=%d", page, pageSize)
	if updatedAfter != nil {
		path += "&updated_after=" + updatedAfter.Format(time.RFC3339)
	}
	if includeInactive {
		path += "&include_inactive=true"
	}
	var result ProductListResult
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) GetProduct(ctx context.Context, productID int) (*UpstreamProduct, error) {
	path := fmt.Sprintf("/api/v1/upstream/products/%d", productID)
	var result struct {
		OK      bool            `json:"ok"`
		Product UpstreamProduct `json:"product"`
	}
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		var httpErr *UpstreamHTTPError
		if errors.As(err, &httpErr) {
			switch httpErr.Code {
			case "product_deleted", "product_not_found":
				return nil, ErrUpstreamProductDeleted
			case "product_unavailable":
				return nil, ErrUpstreamProductUnavailable
			}
		}
		return nil, err
	}
	return &result.Product, nil
}

func (c *Client) CreateOrder(ctx context.Context, req CreateOrderReq) (*CreateOrderResp, error) {
	var result CreateOrderResp
	if err := c.do(ctx, http.MethodPost, "/api/v1/upstream/orders", req, &result); err != nil {
		var httpErr *UpstreamHTTPError
		if errors.As(err, &httpErr) && httpErr.Code != "" {
			return &CreateOrderResp{OK: false, ErrorCode: httpErr.Code, ErrorMessage: httpErr.Message}, nil
		}
		return nil, err
	}
	return &result, nil
}

func (c *Client) GetOrder(ctx context.Context, orderID int64) (*UpstreamOrderDetail, error) {
	path := fmt.Sprintf("/api/v1/upstream/orders/%d", orderID)
	var result UpstreamOrderDetail
	if err := c.do(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) CancelOrder(ctx context.Context, orderID int64) error {
	path := fmt.Sprintf("/api/v1/upstream/orders/%d/cancel", orderID)
	var result struct {
		OK bool `json:"ok"`
	}
	if err := c.do(ctx, http.MethodPost, path, nil, &result); err != nil {
		var httpErr *UpstreamHTTPError
		if errors.As(err, &httpErr) && httpErr.Code == "cancel_not_allowed" {
			return fmt.Errorf("%w: %s", ErrUpstreamCancelNotAllowed, httpErr.Message)
		}
		return err
	}
	if !result.OK {
		return errors.New("cancel order failed")
	}
	return nil
}

// do sends a signed request with simple client-side pacing and limited retries.
func (c *Client) do(ctx context.Context, method, path string, body any, result any) error {
	var bodyBytes []byte
	if body != nil {
		var err error
		bodyBytes, err = json.Marshal(body)
		if err != nil {
			return err
		}
	}
	signPath := path
	if idx := strings.Index(path, "?"); idx > 0 {
		signPath = path[:idx]
	}
	pacerFor(c.baseURL + "|" + c.apiKey).wait(ctx)

	const maxAttempts = 3
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		timestamp := time.Now().Unix()
		signature := Sign(c.apiSecret, method, signPath, timestamp, bodyBytes)
		var reader io.Reader
		if bodyBytes != nil {
			reader = bytes.NewReader(bodyBytes)
		}
		req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reader)
		if err != nil {
			return err
		}
		req.Header.Set(HeaderApiKey, c.apiKey)
		req.Header.Set(HeaderTimestamp, strconv.FormatInt(timestamp, 10))
		req.Header.Set(HeaderSignature, signature)
		if bodyBytes != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := c.http.Do(req)
		if err != nil {
			return err
		}
		respBody, readErr := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if readErr != nil {
			return readErr
		}
		if resp.StatusCode == http.StatusOK {
			if result != nil {
				if err := json.Unmarshal(respBody, result); err != nil {
					return fmt.Errorf("unmarshal upstream response: %w", err)
				}
			}
			return nil
		}
		if attempt < maxAttempts && shouldRetry(resp.StatusCode, method) {
			wait := retryWait(resp, attempt)
			if deadline, ok := ctx.Deadline(); ok && time.Until(deadline) <= wait {
				return newHTTPError(resp.StatusCode, respBody)
			}
			timer := time.NewTimer(wait)
			select {
			case <-timer.C:
			case <-ctx.Done():
				timer.Stop()
				return newHTTPError(resp.StatusCode, respBody)
			}
			continue
		}
		return newHTTPError(resp.StatusCode, respBody)
	}
	return errors.New("upstream request failed")
}

func newHTTPError(status int, body []byte) error {
	var payload struct {
		Code    string `json:"error_code"`
		Message string `json:"error_message"`
	}
	_ = json.Unmarshal(body, &payload)
	return &UpstreamHTTPError{Status: status, Code: payload.Code, Message: payload.Message, Body: string(body)}
}

func shouldRetry(status int, method string) bool {
	if status == http.StatusTooManyRequests {
		return true
	}
	if method == http.MethodGet || method == http.MethodHead {
		switch status {
		case http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
			return true
		}
	}
	return false
}

func retryWait(resp *http.Response, attempt int) time.Duration {
	wait := time.Duration(attempt) * time.Second
	if raw := strings.TrimSpace(resp.Header.Get("Retry-After")); raw != "" {
		if seconds, err := strconv.Atoi(raw); err == nil && seconds >= 0 {
			wait = time.Duration(seconds) * time.Second
		}
	}
	if wait > 30*time.Second {
		wait = 30 * time.Second
	}
	return wait
}

// bodyMD5 is kept for parity/debugging and used by tests.
func bodyMD5(body []byte) string {
	sum := md5.Sum(body)
	return hex.EncodeToString(sum[:])
}

// Simple per-remote token bucket. Upstream defaults to 60 requests/minute.
var (
	pacerMu sync.Mutex
	pacers  = map[string]*tokenBucket{}
)

type tokenBucket struct {
	mu     sync.Mutex
	tokens float64
	last   time.Time
}

func pacerFor(key string) *tokenBucket {
	pacerMu.Lock()
	defer pacerMu.Unlock()
	bucket, ok := pacers[key]
	if !ok {
		bucket = &tokenBucket{tokens: 10}
		pacers[key] = bucket
	}
	return bucket
}

func (b *tokenBucket) wait(ctx context.Context) {
	const interval = 1100 * time.Millisecond
	const burst = 10.0
	for {
		b.mu.Lock()
		now := time.Now()
		if b.last.IsZero() {
			b.last = now
		}
		b.tokens += float64(now.Sub(b.last)) / float64(interval)
		if b.tokens > burst {
			b.tokens = burst
		}
		b.last = now
		if b.tokens >= 1 {
			b.tokens--
			b.mu.Unlock()
			return
		}
		wait := time.Duration((1 - b.tokens) * float64(interval))
		b.mu.Unlock()
		timer := time.NewTimer(wait)
		select {
		case <-timer.C:
		case <-ctx.Done():
			timer.Stop()
			return
		}
	}
}
