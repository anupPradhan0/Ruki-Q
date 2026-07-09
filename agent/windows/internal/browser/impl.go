package browser

import "context"

type impl interface {
	poll(ctx context.Context)
	drain() []TabSession
}
