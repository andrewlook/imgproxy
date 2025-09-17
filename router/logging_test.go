package router

import (
	"bytes"
	"context"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"

	"github.com/imgproxy/imgproxy/v3/ierrors"
)

func TestGetRequestTag(t *testing.T) {
	t.Run("returns tag when present", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), requestTagCtxKey{}, "test-tag")
		tag := getRequestTag(ctx)
		assert.Equal(t, "test-tag", tag)
	})

	t.Run("returns empty string when not present", func(t *testing.T) {
		ctx := context.Background()
		tag := getRequestTag(ctx)
		assert.Equal(t, "", tag)
	})

	t.Run("returns empty string for wrong type", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), requestTagCtxKey{}, 123)
		tag := getRequestTag(ctx)
		assert.Equal(t, "", tag)
	})
}

func TestLogRequestWithTag(t *testing.T) {
	// Capture log output
	var logOutput bytes.Buffer
	originalOutput := logrus.StandardLogger().Out
	logrus.SetOutput(&logOutput)
	logrus.SetFormatter(&logrus.JSONFormatter{})
	defer func() {
		logrus.SetOutput(originalOutput)
		logrus.SetFormatter(&logrus.TextFormatter{})
	}()

	t.Run("includes request tag in log when present", func(t *testing.T) {
		logOutput.Reset()

		req := httptest.NewRequest("GET", "/test?tag=mobile-app", nil)
		ctx := context.WithValue(req.Context(), requestTagCtxKey{}, "mobile-app")
		req = req.WithContext(ctx)

		LogRequest("test-123", req)

		logStr := logOutput.String()
		assert.Contains(t, logStr, `"request_tag":"mobile-app"`)
		assert.Contains(t, logStr, `"request_id":"test-123"`)
		assert.Contains(t, logStr, `"method":"GET"`)
		assert.Contains(t, logStr, "Started /test?tag=mobile-app")
	})

	t.Run("does not include request tag when not present", func(t *testing.T) {
		logOutput.Reset()

		req := httptest.NewRequest("GET", "/test", nil)

		LogRequest("test-456", req)

		logStr := logOutput.String()
		assert.NotContains(t, logStr, "request_tag")
		assert.Contains(t, logStr, `"request_id":"test-456"`)
		assert.Contains(t, logStr, "Started /test")
	})
}

func TestLogResponseWithTag(t *testing.T) {
	// Capture log output
	var logOutput bytes.Buffer
	originalOutput := logrus.StandardLogger().Out
	logrus.SetOutput(&logOutput)
	logrus.SetFormatter(&logrus.JSONFormatter{})
	defer func() {
		logrus.SetOutput(originalOutput)
		logrus.SetFormatter(&logrus.TextFormatter{})
	}()

	t.Run("includes request tag in response log when present", func(t *testing.T) {
		logOutput.Reset()

		req := httptest.NewRequest("GET", "/test?tag=web-dashboard", nil)
		ctx := context.WithValue(req.Context(), requestTagCtxKey{}, "web-dashboard")
		req = req.WithContext(ctx)

		LogResponse("test-789", req, 200, nil)

		logStr := logOutput.String()
		assert.Contains(t, logStr, `"request_tag":"web-dashboard"`)
		assert.Contains(t, logStr, `"request_id":"test-789"`)
		assert.Contains(t, logStr, `"status":200`)
	})

	t.Run("includes request tag with additional fields", func(t *testing.T) {
		logOutput.Reset()

		req := httptest.NewRequest("GET", "/test?tag=api", nil)
		ctx := context.WithValue(req.Context(), requestTagCtxKey{}, "api")
		req = req.WithContext(ctx)

		additional := logrus.Fields{
			"image_url": "https://example.com/image.jpg",
			"custom":    "value",
		}

		LogResponse("test-999", req, 200, nil, additional)

		logStr := logOutput.String()
		assert.Contains(t, logStr, `"request_tag":"api"`)
		assert.Contains(t, logStr, `"image_url":"https://example.com/image.jpg"`)
		assert.Contains(t, logStr, `"custom":"value"`)
	})

	t.Run("includes error and request tag", func(t *testing.T) {
		logOutput.Reset()

		req := httptest.NewRequest("GET", "/test?tag=error-test", nil)
		ctx := context.WithValue(req.Context(), requestTagCtxKey{}, "error-test")
		req = req.WithContext(ctx)

		// Create a simple error using ierrors.Wrap
		err := ierrors.Wrap(fmt.Errorf("Test error"), 0)

		LogResponse("test-error", req, 500, err)

		logStr := logOutput.String()
		assert.Contains(t, logStr, `"request_tag":"error-test"`)
		assert.Contains(t, logStr, `"status":500`)
	})

	t.Run("does not include request tag when not present", func(t *testing.T) {
		logOutput.Reset()

		req := httptest.NewRequest("GET", "/test", nil)

		LogResponse("test-no-tag", req, 200, nil)

		logStr := logOutput.String()
		assert.NotContains(t, logStr, "request_tag")
		assert.Contains(t, logStr, `"request_id":"test-no-tag"`)
	})
}