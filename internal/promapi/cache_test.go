package promapi

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/stretchr/testify/require"
)

func TestQueryCacheOnlySet(t *testing.T) {
	mockErr := errors.New("Fake Error")
	cache := newQueryCache(time.Minute, time.Now)

	var i uint64
	for i = 1; i <= 100; i++ {
		cache.set(i, mockErr, 0)
	}

	require.Len(t, cache.entries, 100)
	require.Equal(t, 0, cache.evictions)
}

func TestQueryCacheReplace(t *testing.T) {
	mockErr := errors.New("Fake Error")
	cache := newQueryCache(time.Minute, time.Now)

	cache.set(6, mockErr, 0)
	cache.set(6, mockErr, 0)
	cache.set(6, mockErr, 0)

	require.Len(t, cache.entries, 1)
	require.Equal(t, 0, cache.evictions)
}

func TestQueryCacheGetAndSet(t *testing.T) {
	mockErr := errors.New("Fake Error")
	cache := newQueryCache(time.Minute, time.Now)

	var i uint64
	for i = 1; i <= 100; i++ {
		// first get
		v, ok := cache.get(i, "/foo")
		require.False(t, ok, "should be missing from cache on first get")
		require.Zero(t, v)

		// first set
		cache.set(i, mockErr, time.Minute)

		// second get, should be in cache now
		v, ok = cache.get(i, "/foo")
		require.True(t, ok, "should be present in cache on third get")
		require.NotZero(t, v)
		require.Equal(t, mockErr, v)
	}

	require.Len(t, cache.entries, 100)
	require.Equal(t, 100, cache.stats["/foo"].hits)
	require.Equal(t, 100, cache.stats["/foo"].misses)
	require.Equal(t, 0, cache.evictions)

	cache.gc()
	require.Len(t, cache.entries, 100)
	require.Equal(t, 100, cache.stats["/foo"].hits)
	require.Equal(t, 100, cache.stats["/foo"].misses)
	require.Equal(t, 0, cache.evictions)
}

func TestQueryCachePurgeZeroTTL(t *testing.T) {
	const maxSize = 100
	mockErr := errors.New("Fake Error")
	now := time.Unix(100, 0)
	cache := newQueryCache(time.Minute, func() time.Time { return now })

	var i uint64
	for i = 1; i <= maxSize; i++ {
		cache.set(i, mockErr, 0)
		_, _ = cache.get(i, "/foo")
	}
	require.Len(t, cache.entries, 100)
	require.Equal(t, 0, cache.evictions)

	now = now.Add(time.Second)

	cache.gc()
	require.Len(t, cache.entries, 100)
	require.Equal(t, 0, cache.evictions)
}

func TestQueryCachePurgeExpired(t *testing.T) {
	const maxSize = 100
	mockErr := errors.New("Fake Error")
	cache := newQueryCache(time.Minute, time.Now)

	var i uint64
	for i = 1; i <= maxSize; i++ {
		_, _ = cache.get(i, "/foo")
		_, _ = cache.get(i, "/foo")
		cache.set(i, mockErr, time.Second)
		_, _ = cache.get(i, "/foo")
	}
	require.Len(t, cache.entries, 100)
	require.Equal(t, 0, cache.evictions)

	for i = 1; i <= maxSize/2; i++ {
		cache.entries[i].expiresAt = time.Now().Add(time.Second * -1)
	}

	cache.gc()
	require.Len(t, cache.entries, 50)
	require.Equal(t, 50, cache.evictions)
}

func TestQueryCacheGetExpiredEntryIsMiss(t *testing.T) {
	mockErr := errors.New("Fake Error")
	now := time.Unix(100, 0)
	cache := newQueryCache(time.Minute, func() time.Time {
		return now
	})

	cache.set(1, mockErr, time.Second)

	v, ok := cache.get(1, "/foo")
	require.True(t, ok)
	require.Equal(t, mockErr, v)

	now = now.Add(2 * time.Second)

	v, ok = cache.get(1, "/foo")
	require.False(t, ok)
	require.Zero(t, v)
	require.Equal(t, 1, cache.stats["/foo"].hits)
	require.Equal(t, 1, cache.stats["/foo"].misses)
}

func TestQueryCacheEvictMaxStale(t *testing.T) {
	mockErr := errors.New("Fake Error")
	now := time.Unix(100, 0)
	cache := newQueryCache(time.Second, func() time.Time { return now })

	var i, j uint64
	for i = 1; i <= 100; i++ {
		cache.set(i, mockErr, time.Minute)
		for j = 1; j <= i; j++ {
			_, _ = cache.get(i, "/foo")
		}
	}
	require.Len(t, cache.entries, 100)
	require.Equal(t, 0, cache.evictions)

	cache.gc()
	require.Len(t, cache.entries, 100)
	require.Equal(t, 0, cache.evictions)

	now = now.Add(time.Second + time.Millisecond*100)
	for i = 1; i <= 50; i++ {
		_, _ = cache.get(i, "/foo")
	}
	cache.gc()
	require.Len(t, cache.entries, 50)
	require.Equal(t, 50, cache.evictions)

	var ok bool
	for i = 1; i <= 50; i++ {
		_, ok = cache.get(i, "/foo")
		require.True(t, ok)
	}
	for i = 51; i <= 100; i++ {
		_, ok = cache.get(i, "/foo")
		require.False(t, ok)
	}
}

func TestCacheCollector(t *testing.T) {
	cache := newQueryCache(time.Minute, time.Now)

	names := []string{
		"pint_prometheus_cache_size",
		"pint_prometheus_cache_capacity",
		"pint_prometheus_cache_hits_total",
		"pint_prometheus_cache_miss_total",
		"pint_prometheus_cache_evictions_total",
	}

	collector := newCacheCollector(cache, "prom")
	require.NoError(t, testutil.CollectAndCompare(
		collector, strings.NewReader(`
# HELP pint_prometheus_cache_evictions_total Total number of times an entry was evicted from query cache due to size limit or TTL.
# TYPE pint_prometheus_cache_evictions_total counter
pint_prometheus_cache_evictions_total{name="prom"} 0
# HELP pint_prometheus_cache_size Total number of entries currently stored in Prometheus query cache.
# TYPE pint_prometheus_cache_size gauge
pint_prometheus_cache_size{name="prom"} 0
# HELP pint_prometheus_cache_capacity The capacity of Prometheus query cache.
# TYPE pint_prometheus_cache_capacity gauge
pint_prometheus_cache_capacity{name="prom"} 0
`),
		"pint_prometheus_cache_size", "pint_prometheus_cache_capacity", "pint_prometheus_cache_evictions_total",
	))

	var i uint64
	for i = 1; i <= 100; i++ {
		endpoint := fmt.Sprintf("/foo/%d", i%10)
		_, _ = cache.get(i, endpoint)
		_, _ = cache.get(i, endpoint)
		cache.set(i, queryResult{}, time.Minute)
		_, _ = cache.get(i, endpoint)
		cache.set(i, queryResult{}, time.Minute)
		_, _ = cache.get(i, endpoint)
	}

	require.NoError(t, testutil.CollectAndCompare(
		collector, strings.NewReader(`
# HELP pint_prometheus_cache_evictions_total Total number of times an entry was evicted from query cache due to size limit or TTL.
# TYPE pint_prometheus_cache_evictions_total counter
pint_prometheus_cache_evictions_total{name="prom"} 0
# HELP pint_prometheus_cache_hits_total Total number of query cache hits.
# TYPE pint_prometheus_cache_hits_total counter
pint_prometheus_cache_hits_total{endpoint="/foo/0",name="prom"} 20
pint_prometheus_cache_hits_total{endpoint="/foo/1",name="prom"} 20
pint_prometheus_cache_hits_total{endpoint="/foo/2",name="prom"} 20
pint_prometheus_cache_hits_total{endpoint="/foo/3",name="prom"} 20
pint_prometheus_cache_hits_total{endpoint="/foo/4",name="prom"} 20
pint_prometheus_cache_hits_total{endpoint="/foo/5",name="prom"} 20
pint_prometheus_cache_hits_total{endpoint="/foo/6",name="prom"} 20
pint_prometheus_cache_hits_total{endpoint="/foo/7",name="prom"} 20
pint_prometheus_cache_hits_total{endpoint="/foo/8",name="prom"} 20
pint_prometheus_cache_hits_total{endpoint="/foo/9",name="prom"} 20
# HELP pint_prometheus_cache_miss_total Total number of query cache misses.
# TYPE pint_prometheus_cache_miss_total counter
pint_prometheus_cache_miss_total{endpoint="/foo/0",name="prom"} 20
pint_prometheus_cache_miss_total{endpoint="/foo/1",name="prom"} 20
pint_prometheus_cache_miss_total{endpoint="/foo/2",name="prom"} 20
pint_prometheus_cache_miss_total{endpoint="/foo/3",name="prom"} 20
pint_prometheus_cache_miss_total{endpoint="/foo/4",name="prom"} 20
pint_prometheus_cache_miss_total{endpoint="/foo/5",name="prom"} 20
pint_prometheus_cache_miss_total{endpoint="/foo/6",name="prom"} 20
pint_prometheus_cache_miss_total{endpoint="/foo/7",name="prom"} 20
pint_prometheus_cache_miss_total{endpoint="/foo/8",name="prom"} 20
pint_prometheus_cache_miss_total{endpoint="/foo/9",name="prom"} 20
# HELP pint_prometheus_cache_size Total number of entries currently stored in Prometheus query cache.
# TYPE pint_prometheus_cache_size gauge
pint_prometheus_cache_size{name="prom"} 100
# HELP pint_prometheus_cache_capacity The capacity of Prometheus query cache.
# TYPE pint_prometheus_cache_capacity gauge
pint_prometheus_cache_capacity{name="prom"} 100
`),
		names...,
	))

	for i = 101; i <= 110; i++ {
		endpoint := fmt.Sprintf("/foo/%d", i%10)
		_, _ = cache.get(i, endpoint)
		_, _ = cache.get(i, endpoint)
		cache.set(i, queryResult{}, time.Minute)
	}

	require.NoError(t, testutil.CollectAndCompare(
		collector, strings.NewReader(`
# HELP pint_prometheus_cache_evictions_total Total number of times an entry was evicted from query cache due to size limit or TTL.
# TYPE pint_prometheus_cache_evictions_total counter
pint_prometheus_cache_evictions_total{name="prom"} 0
# HELP pint_prometheus_cache_hits_total Total number of query cache hits.
# TYPE pint_prometheus_cache_hits_total counter
pint_prometheus_cache_hits_total{endpoint="/foo/0",name="prom"} 20
pint_prometheus_cache_hits_total{endpoint="/foo/1",name="prom"} 20
pint_prometheus_cache_hits_total{endpoint="/foo/2",name="prom"} 20
pint_prometheus_cache_hits_total{endpoint="/foo/3",name="prom"} 20
pint_prometheus_cache_hits_total{endpoint="/foo/4",name="prom"} 20
pint_prometheus_cache_hits_total{endpoint="/foo/5",name="prom"} 20
pint_prometheus_cache_hits_total{endpoint="/foo/6",name="prom"} 20
pint_prometheus_cache_hits_total{endpoint="/foo/7",name="prom"} 20
pint_prometheus_cache_hits_total{endpoint="/foo/8",name="prom"} 20
pint_prometheus_cache_hits_total{endpoint="/foo/9",name="prom"} 20
# HELP pint_prometheus_cache_miss_total Total number of query cache misses.
# TYPE pint_prometheus_cache_miss_total counter
pint_prometheus_cache_miss_total{endpoint="/foo/0",name="prom"} 22
pint_prometheus_cache_miss_total{endpoint="/foo/1",name="prom"} 22
pint_prometheus_cache_miss_total{endpoint="/foo/2",name="prom"} 22
pint_prometheus_cache_miss_total{endpoint="/foo/3",name="prom"} 22
pint_prometheus_cache_miss_total{endpoint="/foo/4",name="prom"} 22
pint_prometheus_cache_miss_total{endpoint="/foo/5",name="prom"} 22
pint_prometheus_cache_miss_total{endpoint="/foo/6",name="prom"} 22
pint_prometheus_cache_miss_total{endpoint="/foo/7",name="prom"} 22
pint_prometheus_cache_miss_total{endpoint="/foo/8",name="prom"} 22
pint_prometheus_cache_miss_total{endpoint="/foo/9",name="prom"} 22
# HELP pint_prometheus_cache_size Total number of entries currently stored in Prometheus query cache.
# TYPE pint_prometheus_cache_size gauge
pint_prometheus_cache_size{name="prom"} 110
# HELP pint_prometheus_cache_capacity The capacity of Prometheus query cache.
# TYPE pint_prometheus_cache_capacity gauge
pint_prometheus_cache_capacity{name="prom"} 110
`),
		names...,
	))
}

func BenchmarkQueryCacheOnlySet(b *testing.B) {
	mockErr := errors.New("Fake Error")
	cache := newQueryCache(time.Minute, time.Now)

	b.ResetTimer()
	for b.Loop() {
		cache.set(1, mockErr, 0)
	}
}

func BenchmarkQueryCacheSetGrow(b *testing.B) {
	if testing.Short() {
		b.SkipNow()
	}

	const maxSize = 1000
	mockErr := errors.New("Fake Error")
	cache := newQueryCache(time.Minute, time.Now)

	var i uint64
	for i = 1; i <= maxSize; i++ {
		cache.set(i, mockErr, 0)
	}

	b.ResetTimer()
	for n := 1; n <= b.N; n++ {
		cache.set(uint64(maxSize+n), mockErr, 0)
	}
}

func BenchmarkQueryCacheGetMiss(b *testing.B) {
	if testing.Short() {
		b.SkipNow()
	}

	cache := newQueryCache(time.Minute, time.Now)
	b.ResetTimer()
	for n := 0; b.Loop(); n++ {
		cache.get(uint64(n), "/foo")
	}
}

func BenchmarkQueryCacheGC(b *testing.B) {
	if testing.Short() {
		b.SkipNow()
	}

	mockErr := errors.New("Fake Error")

	for _, percent := range []uint64{0, 1, 10, 20, 25, 50, 75, 99, 100} {
		b.Run(fmt.Sprintf("%d%%", percent), func(b *testing.B) {
			const size uint64 = 1000
			for b.Loop() {
				b.StopTimer()
				var (
					now time.Time
					ttl time.Duration
					mod uint64
				)
				cache := newQueryCache(time.Hour, func() time.Time {
					return now
				})
				if percent > 0 {
					mod = uint64(float64(size) / (float64(size) * float64(percent) / 100.0))
				}

				for i := range size {
					switch {
					case mod == 0:
						ttl = 0
					case percent == 100:
						ttl = time.Millisecond
					case i%mod == 0:
						ttl = time.Millisecond
					default:
						ttl = 0
					}
					cache.set(i, mockErr, ttl)
				}

				// Bump capacity by test percent to trigger map re-alloc.
				cache.capacity += int(float64(size) * float64(percent) / 100.0)

				now = now.Add(time.Second)
				b.StartTimer()
				cache.gc()
			}
		})
	}
}
