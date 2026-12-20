package tunnel

import (
	"runtime"
	"testing"
)

func BenchmarkSessionAllocation(b *testing.B) {
	b.ReportAllocs()
	var live [256]*session
	for i := 0; i < b.N; i++ {
		live[i%len(live)] = new(session)
	}
	runtime.KeepAlive(live)
}

func BenchmarkTrackSession(b *testing.B) {
	s := &Server{sessions: make(map[*session]struct{})}
	b.ReportAllocs()
	for b.Loop() {
		ss, _ := s.track(nil)
		s.untrack(ss)
		s.wg.Done()
	}
}

func BenchmarkCopyBufferAllocation(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		_ = copyBufPool.New()
	}
}
