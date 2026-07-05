package monitor_test

import (
	"testing"
	"time"

	"github.com/sgdevelopers29-afk/GoKit-Lite/monitor"
)

func BenchmarkMonitorRecord(b *testing.B) {
	m := monitor.New("benchmark_monitor")

	b.Run("RecordRequest", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			m.RecordRequest()
		}
	})

	b.Run("RecordSuccess", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			m.RecordSuccess()
		}
	})

	b.Run("RecordError", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			m.RecordError()
		}
	})

	b.Run("RecordLatency", func(b *testing.B) {
		d := 50 * time.Millisecond
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			m.RecordLatency(d)
		}
	})
}
