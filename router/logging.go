package router

import (
	"context"
	"net"
	"net/http"

	"github.com/imgproxy/imgproxy/v3/ierrors"
	log "github.com/sirupsen/logrus"
)

type requestTagCtxKey struct{}

// getRequestTag extracts the request tag from context if present
func getRequestTag(ctx context.Context) string {
	if tag, ok := ctx.Value(requestTagCtxKey{}).(string); ok {
		return tag
	}
	return ""
}

func LogRequest(reqID string, r *http.Request) {
	path := r.RequestURI

	clientIP, _, _ := net.SplitHostPort(r.RemoteAddr)

	fields := log.Fields{
		"request_id": reqID,
		"method":     r.Method,
		"client_ip":  clientIP,
	}

	if requestTag := getRequestTag(r.Context()); len(requestTag) > 0 {
		fields["request_tag"] = requestTag
	}

	log.WithFields(fields).Infof("Started %s", path)
}

func LogResponse(reqID string, r *http.Request, status int, err *ierrors.Error, additional ...log.Fields) {
	var level log.Level

	switch {
	case status >= 500 || (err != nil && err.StatusCode() >= 500):
		level = log.ErrorLevel
	case status >= 400:
		level = log.WarnLevel
	default:
		level = log.InfoLevel
	}

	clientIP, _, _ := net.SplitHostPort(r.RemoteAddr)

	fields := log.Fields{
		"request_id": reqID,
		"method":     r.Method,
		"status":     status,
		"client_ip":  clientIP,
	}

	if requestTag := getRequestTag(r.Context()); len(requestTag) > 0 {
		fields["request_tag"] = requestTag
	}

	if err != nil {
		fields["error"] = err

		if level <= log.ErrorLevel {
			if stack := err.FormatStack(); len(stack) > 0 {
				fields["stack"] = stack
			}
		}
	}

	for _, f := range additional {
		for k, v := range f {
			fields[k] = v
		}
	}

	log.WithFields(fields).Logf(
		level,
		"Completed in %s %s", ctxTime(r.Context()), r.RequestURI,
	)
}
