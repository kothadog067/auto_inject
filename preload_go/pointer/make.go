package pointer

func Make[T any](t T) *T {
	return &t
}
