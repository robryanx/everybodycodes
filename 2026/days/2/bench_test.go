package main

import "testing"

// Standard benchmark for a day: expects part1, part2 and part3 to exist.
// Copy this file unchanged for each new day and run with:
//
//	go test -bench . -run '^$' ./2026/days/<day>/

// goos: linux
// goarch: amd64
// pkg: github.com/robryanx/everybodycodes/2026/days/2
// cpu: AMD Ryzen 7 7800X3D 8-Core Processor

// BenchmarkPart1-16          36444             31576 ns/op           25627 B/op        314 allocs/op
func BenchmarkPart1(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		part1()
	}
}

// BenchmarkPart2-16           1569            733093 ns/op          469235 B/op       6624 allocs/op
func BenchmarkPart2(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		part2()
	}
}

// BenchmarkPart3-16            229           5084995 ns/op         4003708 B/op      48321 allocs/op
func BenchmarkPart3(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		part3()
	}
}
