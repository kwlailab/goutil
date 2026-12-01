package candy

import "context"

func CIn[T any](ctx context.Context, ch chan<- T, value T) {
	select {
	case <-ctx.Done():
		return
	case ch <- value:
	}
}
