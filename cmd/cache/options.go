package cache

import "time"

type Option func(*ttlCache)

func WithTTL(ttl time.Duration) Option {
	return func(c *ttlCache) {
		c.ttl = ttl
	}
}
