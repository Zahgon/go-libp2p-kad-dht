package testing

type TestValidator struct{}

func (TestValidator) Select(_ string, bs [][]byte) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (TestValidator) Validate(_ string, b []byte) error { _ = "STUB: not implemented"; return nil }
