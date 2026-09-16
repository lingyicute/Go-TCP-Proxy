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
