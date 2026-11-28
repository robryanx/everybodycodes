package main

import "testing"

// Standard benchmark for a day: expects part1, part2 and part3 to exist.
// Copy this file unchanged for each new day and run with:
//
//	go test -bench . -run '^$' ./2026/days/<day>/

// goos: linux
// goarch: amd64
// pkg: github.com/robryanx/everybodycodes/2026/days/3
// cpu: AMD Ryzen 7 7800X3D 8-Core Processor

// BenchmarkPart1-16         122490              9012 ns/op            5844 B/op         34 allocs/op
func BenchmarkPart1(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		part1()
	}
}

// BenchmarkPart2-16           7594            137645 ns/op           71502 B/op       1524 allocs/op
func BenchmarkPart2(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		part2()
	}
}

// BenchmarkPart3-16             73          14555227 ns/op           37656 B/op        774 allocs/op
func BenchmarkPart3(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		part3()
	}
}
