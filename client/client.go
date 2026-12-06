// Package client provides an HTTP client for communicating with the Vikunja API.
// All resource-specific clients (tasks, projects, etc.) build on top of this base.
package client

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jeffWelling/vkj/config"
	"github.com/jeffWelling/vkj/logging"
	"github.com/jeffWelling/vkj/output"
	"github.com/jeffWelling/vkj/version"
)

// PaginationInfo holds pagination metadata extracted from Vikunja response headers.
type PaginationInfo struct {
	TotalPages  int
	ResultCount int
}

// Client is the base HTTP client for the Vikunja API.
type Client struct {
	cfg           *config.Config
	http          *http.Client
	logger        *logging.Logger
	versionOnce   sync.Once
	ServerVersion string // populated after the first API call
}

// New creates a new Client using the provided config and logger.
// If insecure is true, TLS certificate verification is skipped.
// The default transport is cloned to avoid mutating the global.
func New(cfg *config.Config, logger *logging.Logger, insecure bool) *Client {
	clientCfg := *cfg
	if normalized, err := config.NormalizeServerURL(clientCfg.ServerURL); err == nil {
		clientCfg.ServerURL = normalized
	}

	transport := http.DefaultTransport.(*http.Transport).Clone()

	if insecure {
		if transport.TLSClientConfig == nil {
			transport.TLSClientConfig = &tls.Config{} //nolint:gosec
		}
		transport.TLSClientConfig.InsecureSkipVerify = true //nolint:gosec
	}

	httpClient := &http.Client{
		Timeout:   time.Duration(cfg.Timeout) * time.Second,
		Transport: transport,
	}

	return &Client{
		cfg:    &clientCfg,
		http:   httpClient,
		logger: logger,
	}
}

// Get performs a GET request to path and returns the raw JSON response body.
func (c *Client) Get(path string) (json.RawMessage, error) {
	body, _, err := c.doFull(http.MethodGet, path, nil, nil)
	return body, err
}

// GetWithParams performs a GET request to path with the given query parameters.
func (c *Client) GetWithParams(path string, params url.Values) (json.RawMessage, error) {
	body, _, err := c.doFull(http.MethodGet, path, nil, params)
	return body, err
}

// GetWithPagination performs a GET request and also returns pagination metadata
// extracted from the response headers.
func (c *Client) GetWithPagination(path string, params url.Values) (json.RawMessage, *PaginationInfo, error) {
	return c.doFull(http.MethodGet, path, nil, params)
}

// Create performs a PUT request to path with body marshalled as JSON.
// Vikunja's /api/v1 contract uses PUT for ordinary resource creation.
func (c *Client) Create(path string, body interface{}) (json.RawMessage, error) {
	raw, _, err := c.doFull(http.MethodPut, path, body, nil)
	return raw, err
}

// Update performs a POST request to path with body marshalled as JSON.
// Vikunja's /api/v1 contract uses POST for ordinary resource updates.
func (c *Client) Update(path string, body interface{}) (json.RawMessage, error) {
	raw, _, err := c.doFull(http.MethodPost, path, body, nil)
	return raw, err
}

// Post performs an endpoint-specific POST request.
func (c *Client) Post(path string, body interface{}) (json.RawMessage, error) {
	raw, _, err := c.doFull(http.MethodPost, path, body, nil)
	return raw, err
}

// Put performs an endpoint-specific PUT request.
func (c *Client) Put(path string, body interface{}) (json.RawMessage, error) {
	raw, _, err := c.doFull(http.MethodPut, path, body, nil)
	return raw, err
}

// Patch performs a partial update with PATCH.
func (c *Client) Patch(path string, body interface{}) (json.RawMessage, error) {
	raw, _, err := c.doFull(http.MethodPatch, path, body, nil)
	return raw, err
}

// Delete performs a DELETE request to path.
func (c *Client) Delete(path string) (json.RawMessage, error) {
	raw, _, err := c.doFull(http.MethodDelete, path, nil, nil)
	return raw, err
}

// DeleteWithBody performs a DELETE request to path with a JSON body.
// Used for endpoints where the resource to delete is identified in the body
// rather than the URL (e.g. task relations).
func (c *Client) DeleteWithBody(path string, body interface{}) (json.RawMessage, error) {
	raw, _, err := c.doFull(http.MethodDelete, path, body, nil)
	return raw, err
}

// UploadFile sends a multipart/form-data POST request to path, attaching the
// file at filePath as the "files" form field (Vikunja's expected field name).
// Returns the raw JSON response body or a mapped error.
func (c *Client) UploadFile(path string, filePath string) (json.RawMessage, error) {
	return c.UploadMultipart(path, "files", filePath, nil)
}

// UploadMultipart sends a multipart/form-data POST request with one file and
// optional string fields. fileField must match the endpoint's OpenAPI schema.
func (c *Client) UploadMultipart(path, fileField, filePath string, fields map[string]string) (json.RawMessage, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, output.NewAPIError("validation_error", fmt.Sprintf("failed to open file: %s", err), nil)
	}
	defer f.Close() //nolint:errcheck

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)

	fw, err := mw.CreateFormFile(fileField, filepath.Base(filePath))
	if err != nil {
		return nil, output.NewAPIError("validation_error", fmt.Sprintf("failed to create form file: %s", err), nil)
	}
	if _, err := io.Copy(fw, f); err != nil {
		return nil, output.NewAPIError("validation_error", fmt.Sprintf("failed to copy file data: %s", err), nil)
	}
	for name, value := range fields {
		if err := mw.WriteField(name, value); err != nil {
			return nil, output.NewAPIError("validation_error", fmt.Sprintf("failed to write multipart field %s: %s", name, err), nil)
		}
	}
	if err := mw.Close(); err != nil {
		return nil, output.NewAPIError("validation_error", fmt.Sprintf("failed to close multipart writer: %s", err), nil)
	}

	fullURL := strings.TrimRight(c.cfg.ServerURL, "/") + path

	req, err := http.NewRequest(http.MethodPost, fullURL, &buf)
	if err != nil {
		return nil, output.NewAPIError("validation_error", fmt.Sprintf("failed to build request: %s", err), nil)
	}
	req.Header.Set("Authorization", "Bearer "+c.cfg.Token)
	req.Header.Set("Content-Type", mw.FormDataContentType())

	start := time.Now()
	resp, err := c.http.Do(req)
	duration := time.Since(start)

	if err != nil {
		apiErr := mapNetworkError(err)
		c.logger.Info("http request failed",
			"method", http.MethodPost,
			"path", path,
			"duration_ms", strconv.FormatInt(duration.Milliseconds(), 10),
			"error", apiErr.Code,
		)
		return nil, apiErr
	}
	defer resp.Body.Close() //nolint:errcheck

	c.logger.Info("http request",
		"method", http.MethodPost,
		"path", path,
		"status", strconv.Itoa(resp.StatusCode),
		"duration_ms", strconv.FormatInt(duration.Milliseconds(), 10),
	)

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, output.NewAPIError("server_error", fmt.Sprintf("failed to read response body: %s", err), nil)
	}

	if resp.StatusCode >= 400 {
		return nil, mapHTTPError(resp.StatusCode, respBytes)
	}

	return json.RawMessage(respBytes), nil
}

// DownloadFile sends a GET request to urlPath with auth headers and writes the
// response body to the file at outputPath. Returns an error if the status is
// >= 400 or if the file cannot be created or written.
func (c *Client) DownloadFile(urlPath string, outputPath string) error {
	fullURL := strings.TrimRight(c.cfg.ServerURL, "/") + urlPath

	req, err := http.NewRequest(http.MethodGet, fullURL, nil)
	if err != nil {
		return output.NewAPIError("validation_error", fmt.Sprintf("failed to build request: %s", err), nil)
	}
	req.Header.Set("Authorization", "Bearer "+c.cfg.Token)

	start := time.Now()
	resp, err := c.http.Do(req)
	duration := time.Since(start)

	if err != nil {
		apiErr := mapNetworkError(err)
		c.logger.Info("http request failed",
			"method", http.MethodGet,
			"path", urlPath,
			"duration_ms", strconv.FormatInt(duration.Milliseconds(), 10),
			"error", apiErr.Code,
		)
		return apiErr
	}
	defer resp.Body.Close() //nolint:errcheck

	c.logger.Info("http request",
		"method", http.MethodGet,
		"path", urlPath,
		"status", strconv.Itoa(resp.StatusCode),
		"duration_ms", strconv.FormatInt(duration.Milliseconds(), 10),
	)

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return mapHTTPError(resp.StatusCode, body)
	}

	out, err := os.Create(outputPath)
	if err != nil {
		return output.NewAPIError("validation_error", fmt.Sprintf("failed to create output file: %s", err), nil)
	}
	defer out.Close() //nolint:errcheck

	if _, err := io.Copy(out, resp.Body); err != nil {
		return output.NewAPIError("server_error", fmt.Sprintf("failed to write response to file: %s", err), nil)
	}

	return nil
}

// doFull is the shared request handler for all HTTP methods. It builds the
// full URL, marshals the body, sets headers, executes the request, logs
// details, extracts pagination, and maps errors.
func (c *Client) doFull(method, path string, body interface{}, params url.Values) (json.RawMessage, *PaginationInfo, error) {
	// Build full URL.
	fullURL := strings.TrimRight(c.cfg.ServerURL, "/") + path
	if len(params) > 0 {
		fullURL += "?" + params.Encode()
	}

	// Marshal body to JSON if provided.
	var reqBody io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, nil, output.NewAPIError("validation_error", fmt.Sprintf("failed to marshal request body: %s", err), nil)
		}
		reqBody = bytes.NewReader(data)
	}

	req, err := http.NewRequest(method, fullURL, reqBody)
	if err != nil {
		return nil, nil, output.NewAPIError("validation_error", fmt.Sprintf("failed to build request: %s", err), nil)
	}

	// Set headers.
	req.Header.Set("Authorization", "Bearer "+c.cfg.Token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	// On the first API call, check the server version (non-blocking best-effort).
	c.versionOnce.Do(func() {
		c.checkServerVersion()
	})

	start := time.Now()
	resp, err := c.http.Do(req)
	duration := time.Since(start)

	if err != nil {
		apiErr := mapNetworkError(err)
		c.logger.Info("http request failed",
			"method", method,
			"path", path,
			"duration_ms", strconv.FormatInt(duration.Milliseconds(), 10),
			"error", apiErr.Code,
		)
		return nil, nil, apiErr
	}
	defer resp.Body.Close() //nolint:errcheck

	c.logger.Info("http request",
		"method", method,
		"path", path,
		"status", strconv.Itoa(resp.StatusCode),
		"duration_ms", strconv.FormatInt(duration.Milliseconds(), 10),
	)

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, output.NewAPIError("server_error", fmt.Sprintf("failed to read response body: %s", err), nil)
	}

	c.logger.Debug("http response",
		"method", method,
		"path", path,
		"response_bytes", strconv.Itoa(len(respBytes)),
	)

	// Extract pagination headers.
	var pagination *PaginationInfo
	if totalPagesStr := resp.Header.Get("x-pagination-total-pages"); totalPagesStr != "" {
		pagination = &PaginationInfo{}
		if v, err := strconv.Atoi(totalPagesStr); err == nil {
			pagination.TotalPages = v
		}
		if resultCountStr := resp.Header.Get("x-pagination-result-count"); resultCountStr != "" {
			if v, err := strconv.Atoi(resultCountStr); err == nil {
				pagination.ResultCount = v
			}
		}
	}

	if resp.StatusCode >= 400 {
		return nil, pagination, mapHTTPError(resp.StatusCode, respBytes)
	}

	return json.RawMessage(respBytes), pagination, nil
}

// checkServerVersion fetches /api/v1/info and warns on stderr if the server
// version exceeds MaxTestedServerVersion. Skipped if SkipVersionCheck is set.
// Errors are silently ignored — a version check failure must not block the user.
func (c *Client) checkServerVersion() {
	if c.cfg.SkipVersionCheck {
		return
	}

	infoURL := strings.TrimRight(c.cfg.ServerURL, "/") + "/api/v1/info"
	req, err := http.NewRequest(http.MethodGet, infoURL, nil)
	if err != nil {
		return
	}
	req.Header.Set("Authorization", "Bearer "+c.cfg.Token)
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close() //nolint:errcheck

	if resp.StatusCode != http.StatusOK {
		return
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return
	}

	var info struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(body, &info); err != nil || info.Version == "" {
		return
	}

	c.ServerVersion = info.Version

	if version.IsNewerThan(info.Version, version.MaxTestedServerVersion) {
		fmt.Fprintf(os.Stderr,
			"warning: server version %s is newer than the highest tested version %s — some features may behave unexpectedly\n",
			info.Version, version.MaxTestedServerVersion,
		)
	}
}

// mapHTTPError converts an HTTP status code and response body to an *output.APIError.
func mapHTTPError(status int, body []byte) *output.APIError {
	code := httpStatusToCode(status)
	msg := httpStatusToMessage(status)

	// Attempt to extract Vikunja's error message from the response body.
	if len(body) > 0 {
		var vikunjaErr struct {
			Message string `json:"message"`
		}
		if err := json.Unmarshal(body, &vikunjaErr); err == nil && vikunjaErr.Message != "" {
			msg = vikunjaErr.Message
		}
	}

	return output.NewAPIError(code, msg, nil)
}

// httpStatusToCode maps an HTTP status code to a vkj error code string.
func httpStatusToCode(status int) string {
	switch status {
	case http.StatusUnauthorized:
		return "auth_failed"
	case http.StatusForbidden:
		return "permission_denied"
	case http.StatusNotFound:
		return "not_found"
	case http.StatusConflict:
		return "conflict"
	case http.StatusUnprocessableEntity:
		return "validation_error"
	case http.StatusTooManyRequests:
		return "rate_limited"
	default:
		if status >= 500 {
			return "server_error"
		}
		return "server_error"
	}
}

// httpStatusToMessage returns a default human-readable message for a status code.
func httpStatusToMessage(status int) string {
	switch status {
	case http.StatusUnauthorized:
		return "authentication failed"
	case http.StatusForbidden:
		return "permission denied"
	case http.StatusNotFound:
		return "resource not found"
	case http.StatusConflict:
		return "resource conflict"
	case http.StatusUnprocessableEntity:
		return "validation error"
	case http.StatusTooManyRequests:
		return "rate limited"
	default:
		return fmt.Sprintf("server error (HTTP %d)", status)
	}
}

// mapNetworkError converts a network-level error (timeout, connection refused, etc.)
// to an *output.APIError.
func mapNetworkError(err error) *output.APIError {
	var urlErr *url.Error
	if ok := asURLError(err, &urlErr); ok {
		if urlErr.Timeout() {
			return output.NewAPIError("timeout", "request timed out", nil)
		}
		// Check for connection refused in the error message.
		if strings.Contains(err.Error(), "connection refused") {
			return output.NewAPIError("connection_failed", "connection refused", nil)
		}
	}
	return output.NewAPIError("connection_failed", fmt.Sprintf("request failed: %s", err), nil)
}

// asURLError attempts to unwrap err into a *url.Error.
func asURLError(err error, target **url.Error) bool {
	if ue, ok := err.(*url.Error); ok {
		*target = ue
		return true
	}
	return false
}
