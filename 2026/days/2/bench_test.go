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

// BenchmarkPart1-16          43062             26066 ns/op           12417 B/op        184 allocs/op
func BenchmarkPart1(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		part1()
	}
}

// BenchmarkPart2-16           1875            581306 ns/op          144198 B/op       2724 allocs/op
func BenchmarkPart2(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		part2()
	}
}

// BenchmarkPart3-16            291           3897570 ns/op         1320738 B/op      27025 allocs/op
func BenchmarkPart3(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		part3()
	}
}
