package integration

import (
	"context"
	"fmt"
	"net"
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

func reserveTCPPort(t *testing.T) int {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	assert.NoError(t, err)
	defer func() {
		assert.NoError(t, listener.Close())
	}()

	addr, ok := listener.Addr().(*net.TCPAddr)
	if !ok {
		t.Fatalf("unexpected listener address type %T", listener.Addr())
	}
	if addr.Port <= 0 {
		t.Fatalf("unexpected allocated port %d", addr.Port)
	}
	return addr.Port
}

func hostFromPort(port int) string {
	return fmt.Sprintf("http://localhost:%d", port)
}
