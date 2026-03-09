package greentea

import (
	"strconv"
	"testing"
)

func makeAttrs(n int) *Attr {
	var head *Attr
	for i := 0; i < n; i++ {
		head = &Attr{
			Key:   "attr" + strconv.Itoa(i),
			Value: "value-" + strconv.Itoa(i),
			Next:  head,
		}
	}
	return head
}

func makeSpans(spans, attrsPerSpan int) []Span {
	out := make([]Span, 0, spans)
	for i := 0; i < spans; i++ {
		out = append(out, Span{
			Service: "api",
			Region:  "eu-west",
			UserID:  strconv.Itoa(i),
			Attrs:   makeAttrs(attrsPerSpan),
		})
	}
	return out
}

func BenchmarkProcessSpans_Small(b *testing.B) {
	spans := makeSpans(100, 16)
	b.ReportAllocs()
	for b.Loop() {
		_ = ProcessSpans(spans)
	}
}

func BenchmarkProcessSpans_Medium(b *testing.B) {
	spans := makeSpans(1000, 16)
	b.ReportAllocs()
	for b.Loop() {
		_ = ProcessSpans(spans)
	}
}

func BenchmarkProcessSpans_Large(b *testing.B) {
	spans := makeSpans(4000, 16)
	b.ReportAllocs()
	for b.Loop() {
		_ = ProcessSpans(spans)
	}
}
