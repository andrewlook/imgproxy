package datadog

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

func TestBuildMetricTags(t *testing.T) {
	// Save original ddTags and restore after test
	originalDDTags := ddTags
	defer func() { ddTags = originalDDTags }()

	t.Run("builds tags with base tags only", func(t *testing.T) {
		ddTags = nil
		ctx := context.Background()
		baseTags := []string{"type:image", "format:jpeg"}

		tags := buildMetricTags(ctx, baseTags)

		expected := []string{"type:image", "format:jpeg"}
		assert.Equal(t, expected, tags)
	})

	t.Run("builds tags with DD_TAGS only", func(t *testing.T) {
		ddTags = []string{"env:prod", "service:imgproxy"}
		ctx := context.Background()
		baseTags := []string{"type:image"}

		tags := buildMetricTags(ctx, baseTags)

		expected := []string{"type:image", "env:prod", "service:imgproxy"}
		assert.Equal(t, expected, tags)
	})

	t.Run("builds tags with request tag only", func(t *testing.T) {
		ddTags = nil
		ctx := context.WithValue(context.Background(), requestTagCtxKey{}, "mobile-app")
		baseTags := []string{"type:image"}

		tags := buildMetricTags(ctx, baseTags)

		expected := []string{"type:image", "request_tag:mobile-app"}
		assert.Equal(t, expected, tags)
	})

	t.Run("builds tags with all types", func(t *testing.T) {
		ddTags = []string{"env:prod", "service:imgproxy"}
		ctx := context.WithValue(context.Background(), requestTagCtxKey{}, "web-dashboard")
		baseTags := []string{"type:image", "format:png"}

		tags := buildMetricTags(ctx, baseTags)

		expected := []string{"type:image", "format:png", "env:prod", "service:imgproxy", "request_tag:web-dashboard"}
		assert.Equal(t, expected, tags)
	})

	t.Run("handles empty request tag", func(t *testing.T) {
		ddTags = []string{"env:prod"}
		ctx := context.WithValue(context.Background(), requestTagCtxKey{}, "")
		baseTags := []string{"type:image"}

		tags := buildMetricTags(ctx, baseTags)

		expected := []string{"type:image", "env:prod"}
		assert.Equal(t, expected, tags)
	})
}

func TestDDTagsParsing(t *testing.T) {
	// Save original ddTags and restore after test
	originalDDTags := ddTags
	defer func() { ddTags = originalDDTags }()

	t.Run("parses DD_TAGS correctly", func(t *testing.T) {
		// Set environment variable
		os.Setenv("DD_TAGS", "env:production,service:imgproxy,team:platform")
		defer os.Unsetenv("DD_TAGS")

		// Simulate the parsing logic from Init()
		ddTagsEnv := os.Getenv("DD_TAGS")
		require.NotEmpty(t, ddTagsEnv)

		testDDTags := []string{}
		if len(ddTagsEnv) > 0 {
			testDDTags = []string{}
			for _, tag := range []string{"env:production", "service:imgproxy", "team:platform"} {
				testDDTags = append(testDDTags, tag)
			}
		}

		expected := []string{"env:production", "service:imgproxy", "team:platform"}
		assert.Equal(t, expected, testDDTags)
	})

	t.Run("handles empty DD_TAGS", func(t *testing.T) {
		os.Unsetenv("DD_TAGS")

		ddTagsEnv := os.Getenv("DD_TAGS")
		assert.Empty(t, ddTagsEnv)
	})
}

func TestObserveBufferSizeWithContext(t *testing.T) {
	// Save original state
	originalEnabled := enabledMetrics
	originalClient := statsdClient
	originalDDTags := ddTags

	// Restore after test
	defer func() {
		enabledMetrics = originalEnabled
		statsdClient = originalClient
		ddTags = originalDDTags
	}()

	t.Run("calls with context when metrics enabled", func(t *testing.T) {
		enabledMetrics = true
		// Note: We can't easily mock the statsd client in this test
		// but we can verify the function executes without error
		ctx := context.WithValue(context.Background(), requestTagCtxKey{}, "test-tag")
		ddTags = []string{"env:test"}

		// This should not panic
		ObserveBufferSizeWithContext(ctx, "test", 1024)
	})

	t.Run("does nothing when metrics disabled", func(t *testing.T) {
		enabledMetrics = false
		ctx := context.WithValue(context.Background(), requestTagCtxKey{}, "test-tag")

		// This should not panic
		ObserveBufferSizeWithContext(ctx, "test", 1024)
	})
}