package models

import "errors"

// ErrNoRoute reports that no provider could route the requested pair (for
// example unsupported chains, assets without liquidity, or no available
// route), as opposed to a provider outage. Callers use errors.Is(err,
// ErrNoRoute) to tell routing gaps apart from upstream failures.
var ErrNoRoute = errors.New("no route available")

// NoRouteError marks a provider error as a routing gap while keeping the
// provider's own message intact.
type NoRouteError struct {
	Err error
}

func (e *NoRouteError) Error() string {
	if e.Err == nil {
		return ErrNoRoute.Error()
	}
	return e.Err.Error()
}

func (e *NoRouteError) Unwrap() error { return e.Err }

func (e *NoRouteError) Is(target error) bool { return target == ErrNoRoute }

// NoRoute marks err as a routing gap. Nil input stays nil, and errors that
// are already marked are returned unchanged.
func NoRoute(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, ErrNoRoute) {
		return err
	}
	return &NoRouteError{Err: err}
}

// ErrRateLimited reports that a provider rejected a call because of upstream
// rate limiting (HTTP 429), as opposed to a routing gap or a general outage.
// The cross-chain aggregator pauses a provider briefly after this error instead
// of calling a throttled API on every request.
var ErrRateLimited = errors.New("provider rate limited")

// RateLimitedError marks a provider error as upstream rate limiting while
// keeping the provider's own message intact.
type RateLimitedError struct {
	Err error
}

func (e *RateLimitedError) Error() string {
	if e.Err == nil {
		return ErrRateLimited.Error()
	}
	return e.Err.Error()
}

func (e *RateLimitedError) Unwrap() error { return e.Err }

func (e *RateLimitedError) Is(target error) bool { return target == ErrRateLimited }

// RateLimited marks err as upstream rate limiting. Nil input stays nil, and
// errors that are already marked are returned unchanged.
func RateLimited(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, ErrRateLimited) {
		return err
	}
	return &RateLimitedError{Err: err}
}
