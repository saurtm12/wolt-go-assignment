package runner

import (
	"context"
	"strings"
	"sync"
	"testing"
)

func TestRunClosesInReverseOrder(t *testing.T) {
	var (
		mu    sync.Mutex
		order []string
	)
	appendOrder := func(v string) {
		mu.Lock()
		defer mu.Unlock()
		order = append(order, v)
	}

	r1 := NewFnRunner(
		func() error {
			appendOrder("run-1")
			return nil
		},
		func() error {
			appendOrder("close-1")
			return nil
		},
	)
	r2 := NewFnRunner(
		func() error {
			appendOrder("run-2")
			return nil
		},
		func() error {
			appendOrder("close-2")
			return nil
		},
	)

	if err := Run(context.Background(), r1, r2); err != nil {
		t.Fatalf("Run returned unexpected error: %v", err)
	}

	got := strings.Join(order, ",")
	if got != "run-1,run-2,close-2,close-1" {
		t.Fatalf("unexpected call order: %s", got)
	}
}

func TestRunRecoversPanic(t *testing.T) {
	r := NewFnRunner(
		func() error {
			panic("boom")
		},
		func() error {
			return nil
		},
	)

	err := Run(context.Background(), r)
	if err == nil {
		t.Fatal("expected panic to be converted to an error")
	}
	if !strings.Contains(err.Error(), "observed a panic") {
		t.Fatalf("expected panic error marker, got: %v", err)
	}
}
