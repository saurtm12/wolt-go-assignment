package runner

import (
	"context"
	"fmt"

	"github.com/hashicorp/go-multierror"
)

type Runnable interface {
	Run() error
	Close() error
}

// Run executes all the runnables given to it, ctx can be canceled to control the execution flow from outside.
func Run(ctx context.Context, runnables ...Runnable) error {
	if len(runnables) == 0 {
		return nil
	}

	wg := &multierror.Group{}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	for _, runnable := range runnables {
		runnable := runnable
		started := make(chan struct{})
		wg.Go(func() (err error) {
			defer cancel()
			defer func() { err = recoverPanicOrReturnErr(recover(), err) }()

			close(started)
			return runnable.Run()
		})
		<-started
	}

	<-ctx.Done()

	for i := len(runnables) - 1; i >= 0; i-- {
		runnable := runnables[i]
		started := make(chan struct{})
		wg.Go(func() (err error) {
			defer func() { err = recoverPanicOrReturnErr(recover(), err) }()
			defer close(started)
			return runnable.Close()
		})
		<-started
	}

	return wg.Wait().ErrorOrNil()
}

func recoverPanicOrReturnErr(recover interface{}, err error) error {
	if r := recover; r != nil {
		if e, ok := r.(error); ok {
			return fmt.Errorf("observed a panic %w", e)
		}
		if s, ok := r.(string); ok {
			return fmt.Errorf("observed a panic: %s", s)
		}
		return fmt.Errorf("observed a panic: %#v (%v)", r, r)
	}

	return err
}
