package benchmarks

import (
	"testing"
	"time"

	"core-limiter"
	"golang.org/x/time/rate"
)

// go test -bench=. -benchmem
func BenchmarkEqualizer_ShortTryAcquireStep(b *testing.B) {
	offset := limiter.NewStepOffset(96, 1)
	eq, _ := limiter.NewEqualizer(96, 16, offset)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		eq.TryAcquire()
	}
}

func BenchmarkEqualizer_ShortTryAcquireRandom(b *testing.B) {
	offset := limiter.NewRandomOffset(96)
	eq, _ := limiter.NewEqualizer(96, 16, offset)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		eq.TryAcquire()
	}
}

func BenchmarkEqualizer_ShortNotify(b *testing.B) {
	offset := limiter.NewStepOffset(96, 1)
	eq, _ := limiter.NewEqualizer(96, 16, offset)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		eq.Failure(1)
	}
}

func BenchmarkEqualizer_LongTryAcquireStep(b *testing.B) {
	offset := limiter.NewStepOffset(1048576, 1)
	eq, _ := limiter.NewEqualizer(1048576, 16, offset)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		eq.TryAcquire()
	}
}

func BenchmarkEqualizer_LongTryAcquireRandom(b *testing.B) {
	offset := limiter.NewRandomOffset(1048576)
	eq, _ := limiter.NewEqualizer(1048576, 16, offset)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		eq.TryAcquire()
	}
}

func BenchmarkEqualizer_LongNotify(b *testing.B) {
	offset := limiter.NewStepOffset(1048576, 1)
	eq, _ := limiter.NewEqualizer(1048576, 16, offset)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		eq.Failure(1)
	}
}

func BenchmarkSlider_TryAcquire(b *testing.B) {
	slider, _ := limiter.NewSlider(time.Second, time.Millisecond*100, 32)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		slider.TryAcquire()
	}
}

func BenchmarkTokenBucket_TryAcquire(b *testing.B) {
	tokenBucket, _ := limiter.NewTokenBucket(32, time.Second)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tokenBucket.TryAcquire()
	}
}

func BenchmarkRateLimiter_Allow(b *testing.B) {
	limiterObj := rate.NewLimiter(rate.Limit(32), 32)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		limiterObj.Allow()
	}
}

