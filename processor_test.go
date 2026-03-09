package greentea

import (
	"strconv"
	"testing"
)

func makeLines(n int) []string {
	lines := make([]string, 0, n)
	for i := 0; i < n; i++ {
		line := "ts=1710000000" +
			" level=INFO" +
			" service=api" +
			" region=eu-west" +
			" user=" + strconv.Itoa(i) +
			" action=checkout"
		lines = append(lines, line)
	}
	return lines
}

func BenchmarkProcessLines_Small(b *testing.B) {
	lines := makeLines(100)
	b.ReportAllocs()
	for b.Loop() {
		_ = ProcessLines(lines)
	}
}

func BenchmarkProcessLines_Medium(b *testing.B) {
	lines := makeLines(1000)
	b.ReportAllocs()
	for b.Loop() {
		_ = ProcessLines(lines)
	}
}

func BenchmarkProcessLines_Large(b *testing.B) {
	lines := makeLines(5000)
	b.ReportAllocs()
	for b.Loop() {
		_ = ProcessLines(lines)
	}
}
