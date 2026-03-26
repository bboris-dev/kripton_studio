// Copyright 2026 Boris Borisov

package main

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	// keyCount - max keys count in the cache
	// The number was established in honor of Michael Jackson's birth year.
	keyCount       = 1958
	keyReadCount   = 3
	tasksCount     = keyCount * keyReadCount
	testWorkersNum = 4
)

func TestCache(t *testing.T) {
	keyCh := make(chan int64, tasksCount)

	cacheInst := newCache()

	var wg sync.WaitGroup
	for range testWorkersNum {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for key := range keyCh {
				val, ok := cacheInst.Get(key)
				if !ok {
					cacheInst.Set(key, 1)
				} else {
					cacheInst.Set(key, val+1)
				}
			}
		}()
	}

	for range keyReadCount {
		for key := int64(1); key <= keyCount; key++ {
			keyCh <- key
		}
	}
	close(keyCh)

	wg.Wait()

	sets, reads := cacheInst.Stats()
	require.Equal(t, int64(keyCount), sets, "key setup mismatch")
	require.Equal(t, int64(tasksCount), reads, "key read mismatch")

	for key := int64(1); key <= keyCount; key++ {
		val, ok := cacheInst.Get(key)
		require.True(t, ok)
		require.Equalf(t, int64(3), val, "key '%d' value is invalid", key)
	}
}
