package integration

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

type testClient func(method, path, body string) *http.Response

func setupTestClient(testCaseCtx context.Context, t *testing.T, host string) (testClient, func()) {
	ctx, cancelFunc := context.WithCancel(testCaseCtx)

	client := http.DefaultClient
	return func(method, path, body string) *http.Response {
		req, err := http.NewRequestWithContext(ctx, method, host+path, strings.NewReader(body))
		assert.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(req)
		assert.NoError(t, err)
		return resp
	}, cancelFunc
}

func waitForLive(ctx context.Context, url string) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(500 * time.Millisecond):
		}

		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			continue
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			continue
		}
		if resp != nil && resp.Body != nil {
			_ = resp.Body.Close()
		}
		if resp != nil {
			return
		}
	}
}
