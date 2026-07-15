package coreweave_test

import (
	"context"
	"crypto/tls"
	"errors"
	"net/http"
	"net/url"
	"testing"

	"github.com/coreweave/terraform-provider-coreweave/coreweave"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRetryPolicy(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		ctx       context.Context
		resp      *http.Response
		err       error
		wantRetry bool
		wantErr   bool
		wantErrIs error
	}{
		{
			name:      "too many redirects is not retried",
			ctx:       context.Background(),
			err:       &url.Error{Op: "Get", URL: "http://example.com", Err: errors.New("stopped after 10 redirects")},
			wantRetry: false,
			wantErr:   true,
		},
		{
			name:      "unsupported protocol scheme is not retried",
			ctx:       context.Background(),
			err:       &url.Error{Op: "Get", URL: "ftp://example.com", Err: errors.New("unsupported protocol scheme")},
			wantRetry: false,
			wantErr:   true,
		},
		{
			name:      "invalid header is not retried",
			ctx:       context.Background(),
			err:       &url.Error{Op: "Get", URL: "http://example.com", Err: errors.New("net/http: invalid header field value for \"X-Bad\"")},
			wantRetry: false,
			wantErr:   true,
		},
		{
			name:      "certificate is not trusted string is not retried",
			ctx:       context.Background(),
			err:       &url.Error{Op: "Get", URL: "https://example.com", Err: errors.New("certificate is not trusted")},
			wantRetry: false,
			wantErr:   true,
		},
		{
			name: "tls CertificateVerificationError is not retried",
			ctx:  context.Background(),
			err: &url.Error{
				Op:  "Get",
				URL: "https://example.com",
				Err: &tls.CertificateVerificationError{Err: errors.New("x509: certificate signed by unknown authority")},
			},
			wantRetry: false,
			wantErr:   true,
		},
		{
			name:      "generic transport error is retried",
			ctx:       context.Background(),
			err:       &url.Error{Op: "Get", URL: "http://example.com", Err: errors.New("connection refused")},
			wantRetry: true,
			wantErr:   false,
		},
		{
			name:      "plain error without url.Error is retried",
			ctx:       context.Background(),
			err:       errors.New("temporary network glitch"),
			wantRetry: true,
			wantErr:   false,
		},
		{
			name:      "HTTP 429 is retried",
			ctx:       context.Background(),
			resp:      &http.Response{StatusCode: http.StatusTooManyRequests, Status: "429 Too Many Requests"},
			wantRetry: true,
			wantErr:   false,
		},
		{
			name:      "HTTP 500 is retried",
			ctx:       context.Background(),
			resp:      &http.Response{StatusCode: http.StatusInternalServerError, Status: "500 Internal Server Error"},
			wantRetry: true,
			wantErr:   true,
		},
		{
			name:      "HTTP 502 is retried",
			ctx:       context.Background(),
			resp:      &http.Response{StatusCode: http.StatusBadGateway, Status: "502 Bad Gateway"},
			wantRetry: true,
			wantErr:   true,
		},
		{
			name:      "HTTP 503 is retried",
			ctx:       context.Background(),
			resp:      &http.Response{StatusCode: http.StatusServiceUnavailable, Status: "503 Service Unavailable"},
			wantRetry: true,
			wantErr:   true,
		},
		{
			name:      "HTTP 504 is retried",
			ctx:       context.Background(),
			resp:      &http.Response{StatusCode: http.StatusGatewayTimeout, Status: "504 Gateway Timeout"},
			wantRetry: true,
			wantErr:   true,
		},
		{
			name:      "HTTP 501 is not retried",
			ctx:       context.Background(),
			resp:      &http.Response{StatusCode: http.StatusNotImplemented, Status: "501 Not Implemented"},
			wantRetry: false,
			wantErr:   false,
		},
		{
			name:      "HTTP 200 is not retried",
			ctx:       context.Background(),
			resp:      &http.Response{StatusCode: http.StatusOK, Status: "200 OK"},
			wantRetry: false,
			wantErr:   false,
		},
		{
			name:      "HTTP 400 is not retried",
			ctx:       context.Background(),
			resp:      &http.Response{StatusCode: http.StatusBadRequest, Status: "400 Bad Request"},
			wantRetry: false,
			wantErr:   false,
		},
		{
			name:      "HTTP 404 is not retried",
			ctx:       context.Background(),
			resp:      &http.Response{StatusCode: http.StatusNotFound, Status: "404 Not Found"},
			wantRetry: false,
			wantErr:   false,
		},
		{
			name:      "context canceled is not retried",
			ctx:       canceledContext(),
			wantRetry: false,
			wantErr:   true,
			wantErrIs: context.Canceled,
		},
		{
			name:      "context deadline exceeded is retried",
			ctx:       deadlineExceededContext(),
			wantRetry: true,
			wantErr:   true,
			wantErrIs: context.DeadlineExceeded,
		},
		{
			name:      "err context.DeadlineExceeded is retried",
			ctx:       context.Background(),
			err:       context.DeadlineExceeded,
			wantRetry: true,
			wantErr:   true,
			wantErrIs: context.DeadlineExceeded,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			gotRetry, gotErr := coreweave.RetryPolicy(tt.ctx, tt.resp, tt.err)
			assert.Equal(t, tt.wantRetry, gotRetry)
			if tt.wantErr {
				require.Error(t, gotErr)
			} else {
				require.NoError(t, gotErr)
			}
			if tt.wantErrIs != nil {
				assert.ErrorIs(t, gotErr, tt.wantErrIs)
			}
		})
	}
}

func canceledContext() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

func deadlineExceededContext() context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), 0)
	defer cancel()
	<-ctx.Done()
	return ctx
}
