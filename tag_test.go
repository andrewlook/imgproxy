package main

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetRequestTag(t *testing.T) {
	t.Run("returns tag when present in context", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), requestTagCtxKey{}, "test-surface")
		tag := getRequestTag(ctx)
		assert.Equal(t, "test-surface", tag)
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

	t.Run("returns empty string for nil context value", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), requestTagCtxKey{}, nil)
		tag := getRequestTag(ctx)
		assert.Equal(t, "", tag)
	})
}