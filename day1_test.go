package main

import (
	"os"
	"testing"
)

func loadInput(tb testing.TB) []byte {
	data, err := os.ReadFile("file.txt")
	if err != nil {
		tb.Fatal(err)
	}
	return data
}

// TestSolve guards correctness while you optimize.
// Set want to the answer your original version printed.
func TestSolve(t *testing.T) {
	want := 36376469
	if got := solve(loadInput(t)); want != 0 && got != want {
		t.Fatalf("solve() = %d, want %d", got, want)
	}
}

func BenchmarkSolve(b *testing.B) {
	data := loadInput(b)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		solve(data)
	}
}

// Per-step benchmarks so you can see which stage dominates.
func BenchmarkSplit(b *testing.B) {
	data := loadInput(b)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		split(data)
	}
}

func BenchmarkCount(b *testing.B) {
	words := split(loadInput(b))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		count(words)
	}
}

func BenchmarkCalculate(b *testing.B) {
	counts := count(split(loadInput(b)))
	scratch := make([]int, len(counts))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		copy(scratch, counts) // calculate mutates its input
		calculate(scratch)
	}
}
