// Copyright 2026 Boris Borisov

package main

import (
	"sync"
	"sync/atomic"
)

type cache struct {
	data        map[int64]int64
	setCounter  atomic.Int64
	readCounter atomic.Int64
	mu          sync.RWMutex
}

func newCache() *cache {
	return &cache{
		data: make(map[int64]int64),
	}
}

func (c *cache) Set(key int64, value int64) {
	c.mu.Lock()
	if _, ok := c.data[key]; !ok {
		c.setCounter.Add(1)
	}

	c.data[key] = value
	c.mu.Unlock()
}

func (c *cache) Get(key int64) (int64, bool) {
	c.readCounter.Add(1)

	c.mu.RLock()
	val, ok := c.data[key]
	c.mu.RUnlock()

	if !ok {
		return 0, false
	}

	return val, true
}

func (c *cache) Stats() (sets, reads int64) {
	return c.setCounter.Load(), c.readCounter.Load()
}
