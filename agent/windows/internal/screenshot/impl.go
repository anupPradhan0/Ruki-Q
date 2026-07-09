package screenshot

import "context"

type impl interface {
	collect(ctx context.Context) (*Capture, error)
}
