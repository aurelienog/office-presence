package httpserver

import "context"

type healthCheckerStub struct {
	pingContext func(context.Context) error
}

func (stub *healthCheckerStub) PingContext(ctx context.Context) error {
	if stub.pingContext == nil {
		return nil
	}

	return stub.pingContext(ctx)
}
