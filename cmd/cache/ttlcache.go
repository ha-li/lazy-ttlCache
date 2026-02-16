package cache

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

type item struct {
	value      string
	lastUpdate int64
}

const (
	defaultTTL time.Duration = 10 * time.Second
)

type ttlCache struct {
	mu    sync.RWMutex
	keys  []string
	store map[string]item
	ttl   time.Duration
}

type Cache interface {
	Get(key string) (string, bool)
}

func NewTtl(keysToSave []string, opts ...Option) Cache {
	c := &ttlCache{
		ttl: defaultTTL,
	}

	for _, opt := range opts {
		opt(c)
	}

	c.keys = keysToSave

	c.store = c.load()

	return c
}

// Get returns the value for the given key.
// If the key is not found, it returns an empty string and false.
// If the key is found but is expired, it generates a new value and returns it.
func (c *ttlCache) Get(key string) (string, bool) {
	c.mu.RLock()
	i, found := c.store[key]
	if !found {
		c.mu.RUnlock()
		return "", false
	}

	// check if the item is expired
	if time.Now().Unix()-i.lastUpdate < int64(c.ttl.Seconds()) {
		c.mu.RUnlock()
		return i.value, true
	}
	c.mu.RUnlock()

	c.mu.Lock()
	defer c.mu.Unlock()

	// update the value before returning
	i.value = c.generateValue()
	i.lastUpdate = time.Now().Unix()
	c.store[key] = i

	return i.value, true
}

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// generateValue generates a random string of length 10
func (c *ttlCache) generateValue() string {
	fmt.Println("Generating new value")
	return generateRandomString(10)
}

func generateRandomString(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = charset[rand.IntN(len(charset))]
	}
	return string(b)
}

func (c *ttlCache) load() map[string]item {
	nc := make(map[string]item)
	for _, k := range c.keys {
		nv := c.generateValue() // generate a random value
		i := item{nv, time.Now().Unix()}
		nc[k] = i
	}
	return nc
}
