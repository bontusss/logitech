package geocoder

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"time"
)

// HTTPDoer is the small transport seam used by adapters. Tests inject a
// fixture doer; production uses http.Client with a per-call timeout.
type HTTPDoer interface {
	Do(req *http.Request) (*http.Response, error)
}

func requestJSON(ctx context.Context, doer HTTPDoer, req *http.Request, timeout time.Duration) ([]byte, int, error) {
	if doer == nil {
		doer = http.DefaultClient
	}
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	callCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req = req.WithContext(callCtx)
	response, err := doer.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(callCtx.Err(), context.DeadlineExceeded) {
			return nil, 0, ErrProviderTimeout
		}
		var netErr net.Error
		if errors.As(err, &netErr) && netErr.Timeout() {
			return nil, 0, ErrProviderTimeout
		}
		return nil, 0, ErrProviderUnavailable
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, 4<<20))
	if err != nil {
		if errors.Is(callCtx.Err(), context.DeadlineExceeded) {
			return nil, response.StatusCode, ErrProviderTimeout
		}
		return nil, response.StatusCode, ErrProviderUnavailable
	}
	if response.StatusCode == http.StatusTooManyRequests {
		return body, response.StatusCode, ErrRateLimited
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return body, response.StatusCode, ErrProviderUnavailable
	}
	return body, response.StatusCode, nil
}
