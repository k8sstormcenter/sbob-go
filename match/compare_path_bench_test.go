package match

import (
	"fmt"
	"testing"
)

var sink bool

func profilePaths() []string {
	var ps []string
	for i := 0; i < 1000; i++ {
		ps = append(ps, fmt.Sprintf("/usr/lib/app/module%d/lib%d.so", i, i))
	}
	for i := 0; i < 500; i++ {
		ps = append(ps, fmt.Sprintf("/var/lib/app/⋯/data%d", i))
	}
	ps = append(ps, "/etc/cfg/..⋯/app.yaml", "/tmp/runc-process⋯", "/usr/lib/llvm-⋯/bin/clang")
	return ps
}

func BenchmarkLiteralMiss(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sink = CompareDynamic("/usr/lib/app/module17/lib17.so", "/usr/lib/app/module17/lib18.so")
	}
}

func BenchmarkLiteralHit(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sink = CompareDynamic("/usr/lib/app/module17/lib17.so", "/usr/lib/app/module17/lib17.so")
	}
}

func BenchmarkWholeSegmentToken(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sink = CompareDynamic("/var/lib/app/⋯/data3", "/var/lib/app/7f3a/data3")
	}
}

func BenchmarkInSegmentToken(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sink = CompareDynamic("/etc/cfg/..⋯/app.yaml", "/etc/cfg/..2026_11_30_13_12_28.944788599/app.yaml")
	}
}

func BenchmarkProfileScanMiss(b *testing.B) {
	ps := profilePaths()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hit := false
		for _, p := range ps {
			if CompareDynamic(p, "/opt/other/thing/notlearned.bin") {
				hit = true
				break
			}
		}
		sink = hit
	}
}

func BenchmarkProfileScanLateHit(b *testing.B) {
	ps := profilePaths()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hit := false
		for _, p := range ps {
			if CompareDynamic(p, "/usr/lib/llvm-18/bin/clang") {
				hit = true
				break
			}
		}
		sink = hit
	}
}

func BenchmarkArgMiss(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sink = ArgMatches("--config=/etc/app/one.yaml", "--config=/etc/app/two.yaml")
	}
}
