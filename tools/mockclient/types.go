package mockclient

import (
	"context"
	"time"
)

type options struct {
	ctx             context.Context
	restURL         string
	session         string
	defaultPriority int
	healthTimeout   time.Duration
}

func defaultOptions() options {
	return options{
		ctx:             context.Background(),
		defaultPriority: 100,
		healthTimeout:   5 * time.Second,
	}
}

type Option func(*options)

func WithContext(ctx context.Context) Option {
	return func(o *options) {
		if ctx != nil {
			o.ctx = ctx
		}
	}
}

func WithRestURL(restURL string) Option {
	return func(o *options) {
		o.restURL = restURL
	}
}

func WithSession(session string) Option {
	return func(o *options) {
		o.session = session
	}
}

func WithDefaultPriority(priority int) Option {
	return func(o *options) {
		o.defaultPriority = priority
	}
}

func WithHealthTimeout(timeout time.Duration) Option {
	return func(o *options) {
		if timeout > 0 {
			o.healthTimeout = timeout
		}
	}
}
