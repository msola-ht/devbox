// Package readcache retains the last successful read within one app process.
package readcache

import (
	"context"
	"sync"
	"sync/atomic"
	"time"
)

// Cache serializes reads of one value. Its zero value is ready to use.
type Cache[T any] struct {
	init   sync.Once
	slot   chan struct{}
	latest atomic.Pointer[entry[T]]
}

type entry[T any] struct {
	value  T
	readAt time.Time
}

// Peek returns the last published value without waiting for a read in progress.
func (c *Cache[T]) Peek() (T, bool) {
	if latest := c.latest.Load(); latest != nil {
		return latest.value, true
	}
	var zero T
	return zero, false
}

// Read reuses the cached value unless refresh is requested or maxAge has passed.
// A zero maxAge keeps the value for the lifetime of the cache.
// The loader returns an error if its read was interrupted.
func (c *Cache[T]) Read(ctx context.Context, refresh bool, maxAge time.Duration, load func(context.Context) (T, error)) (T, error) {
	c.init.Do(func() { c.slot = make(chan struct{}, 1) })
	var zero T
	select {
	case c.slot <- struct{}{}:
		defer func() { <-c.slot }()
	case <-ctx.Done():
		return zero, ctx.Err()
	}
	if err := ctx.Err(); err != nil {
		return zero, err
	}
	if latest := c.latest.Load(); !refresh && latest != nil && (maxAge == 0 || time.Since(latest.readAt) < maxAge) {
		return latest.value, nil
	}
	value, err := load(ctx)
	if err != nil {
		return zero, err
	}
	if err := ctx.Err(); err != nil {
		return zero, err
	}
	c.latest.Store(&entry[T]{value: value, readAt: time.Now()})
	return value, nil
}
