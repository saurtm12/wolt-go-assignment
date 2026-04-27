package app

func runClosers(fncs []func()) {
	for _, f := range fncs {
		f()
	}
}

func runSetupFns(fncs []setupFn, c *AppContext) error {
	for _, f := range fncs {
		if err := f(c); err != nil {
			return err
		}
	}
	return nil
}
