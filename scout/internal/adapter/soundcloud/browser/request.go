package browser

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Soless1/SoundScout/scout/internal/entity"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
)

type pageError struct {
	status int
	delay  time.Duration
}

const maxRetryExponent = 5

func (e *pageError) Error() string {
	return fmt.Sprintf("SoundCloud HTTP %d", e.status)
}

func (e *pageError) Unwrap() error {
	if e.status == http.StatusUnauthorized || e.status == http.StatusForbidden {
		return entity.ErrSourceAccess
	}
	return nil
}

func (c *client) read(ctx context.Context, address, entityID, ready, expression string, result any, actions ...chromedp.Action) error {
	return c.perform(ctx, func() error {
		return c.readAttempt(ctx, address, entityID, ready, expression, result, actions...)
	})
}

func (c *client) perform(ctx context.Context, load func() error) error {
	for attempt := 0; ; attempt++ {
		select {
		case c.slots <- struct{}{}:
		case <-ctx.Done():
			return ctx.Err()
		}
		if err := c.waitReady(ctx); err != nil {
			<-c.slots
			return err
		}
		err := load()
		<-c.slots
		if err == nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		var response *pageError
		isHTTP := errors.As(err, &response)
		delay := time.Second * time.Duration(1<<min(attempt, maxRetryExponent))
		if isHTTP {
			delay = max(delay, response.delay)
			if response.status == http.StatusTooManyRequests {
				c.pauseMu.Lock()
				c.pauseUntil = maxTime(c.pauseUntil, time.Now().Add(delay))
				c.pauseMu.Unlock()
			}
		}
		if attempt >= c.retries || (isHTTP && response.status != http.StatusTooManyRequests && response.status < http.StatusInternalServerError) {
			return err
		}
		if err = wait(ctx, delay); err != nil {
			return err
		}
	}
}

func (c *client) waitReady(ctx context.Context) error {
	for {
		c.pauseMu.Lock()
		delay := time.Until(c.pauseUntil)
		c.pauseMu.Unlock()
		if delay > 0 {
			if err := wait(ctx, delay); err != nil {
				return err
			}
		}
		if err := c.limiter.Wait(ctx); err != nil {
			return err
		}
		c.pauseMu.Lock()
		paused := time.Now().Before(c.pauseUntil)
		c.pauseMu.Unlock()
		if !paused {
			return nil
		}
	}
}

func retryAfter(headers network.Headers) time.Duration {
	for key, value := range headers {
		if !strings.EqualFold(key, "Retry-After") {
			continue
		}
		raw := fmt.Sprint(value)
		if seconds, err := strconv.Atoi(raw); err == nil && seconds > 0 {
			return time.Duration(seconds) * time.Second
		}
		if date, err := http.ParseTime(raw); err == nil && time.Until(date) > 0 {
			return time.Until(date)
		}
	}
	return time.Second
}

func wait(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func maxTime(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}
