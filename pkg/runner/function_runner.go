package runner

type FnRunner struct {
	run   func() error
	close func() error
}

// NewFnRunner is a function for constructing a new FnRunner.
func NewFnRunner(runFn, closeFn func() error) *FnRunner {
	return &FnRunner{
		run:   runFn,
		close: closeFn,
	}
}

// Run executes the f.run() function.
func (f *FnRunner) Run() error {
	return f.run()
}

// Close executes the f.close() function.
func (f *FnRunner) Close() error {
	return f.close()
}
