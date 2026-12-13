package collector

import (
	"strings"
	"testing"
)

const healthFixtureBlock = "2026-12-13T08:00:00Z system-health sample\n" +
	"1.91 1.98 1.75 4/2160 873158\n" +
	"Mem:        39Gi        16Gi       8.3Gi\n" +
	"/ 45G total, 39G used, 4.1G avail (91%)\n" +
	"/home 50G total, 40G used, 9.1G avail (80%)\n" +
	"GPU memory: 5988 MiB, 8192 MiB\n" +
	"system-health — Complete\n"

func TestParseHealthUsesFirstMatches(t *testing.T) {
	secondBlock := strings.ReplaceAll(healthFixtureBlock, "45G total", "55G total")
	secondBlock = strings.ReplaceAll(secondBlock, "50G total", "60G total")
	input := healthFixtureBlock + secondBlock
	h := parseHealth(strings.NewReader(input))

	if h.DiskRootUsed != "45G" || h.DiskRootPct != 91 {
		t.Errorf("root disk = %q/%d%%, want first match 45G/91%%", h.DiskRootUsed, h.DiskRootPct)
	}
	if h.DiskHomeUsed != "50G" || h.DiskHomePct != 80 {
		t.Errorf("home disk = %q/%d%%, want first match 50G/80%%", h.DiskHomeUsed, h.DiskHomePct)
	}
	if h.MemTotal != "39G" || h.MemUsed != "16G" || h.MemPct != 41 {
		t.Errorf("memory = %q/%q/%d%%, want 39G/16G/41%%", h.MemTotal, h.MemUsed, h.MemPct)
	}
	if len(h.Load) != 3 || h.Load[0] != 1.91 || h.Load[1] != 1.98 || h.Load[2] != 1.75 {
		t.Errorf("load = %v, want [1.91 1.98 1.75]", h.Load)
	}
	if h.GPUMem != 5988 || h.GPUTotal != 8192 {
		t.Errorf("GPU = %d/%d, want 5988/8192", h.GPUMem, h.GPUTotal)
	}
}

func TestParseHealthHandlesTwoDiskMatchesOnOneLine(t *testing.T) {
	line := "/ 45G total, 39G used, 4.1G avail (91%) /home 50G total, 40G used, 9.1G avail (80%)\n" +
		"1.0 1.1 1.2\n" +
		"Mem: 39Gi 16Gi 8.3Gi\n" +
		"GPU memory: 5988 MiB, 8192 MiB\n"
	h := parseHealth(strings.NewReader(line))

	if h.DiskRootPct != 91 || h.DiskHomePct != 80 {
		t.Errorf("disk percentages = %d/%d, want 91/80", h.DiskRootPct, h.DiskHomePct)
	}
}

func TestParseHealthMissingInputReturnsDefault(t *testing.T) {
	h := parseHealth(strings.NewReader("no health data\n"))
	if h.GPUTotal != 8192 || h.GPUMem != 0 || h.DiskRootPct != 0 || len(h.Load) != 0 {
		t.Errorf("parseHealth() = %+v, want default health", h)
	}
}

func BenchmarkParseHealthLargeLog(b *testing.B) {
	var input strings.Builder
	for i := 0; i < 100_000; i++ {
		input.WriteString(healthFixtureBlock)
	}
	log := input.String()

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		parseHealth(strings.NewReader(log))
	}
}
