package collector

import (
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"syscall"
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

	if h.DiskRootUsed != "39G" || h.DiskRootFree != "4.1G" || h.DiskRootPct != 91 {
		t.Errorf("root disk = %q used/%q free/%d%%, want 39G/4.1G/91%%", h.DiskRootUsed, h.DiskRootFree, h.DiskRootPct)
	}
	if h.DiskHomeUsed != "40G" || h.DiskHomeFree != "9.1G" || h.DiskHomePct != 80 {
		t.Errorf("home disk = %q used/%q free/%d%%, want 40G/9.1G/80%%", h.DiskHomeUsed, h.DiskHomeFree, h.DiskHomePct)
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

func referenceMemLoad(input string) (memTotal, memUsed string, memPct int, load []float64) {
	memRE := regexp.MustCompile(`Mem:\s+(\d+)Gi?\s+([\d.]+)Gi?\s+([\d.]+)Gi?`)
	if m := memRE.FindStringSubmatch(input); m != nil {
		total, _ := strconv.ParseFloat(m[1], 64)
		used, _ := strconv.ParseFloat(m[2], 64)
		if total > 0 {
			memPct = int(used/total*100 + 0.5)
		}
		memTotal = m[1] + "G"
		memUsed = m[2] + "G"
	}

	loadRE := regexp.MustCompile(`(?m)^([\d.]+)\s+([\d.]+)\s+([\d.]+)`)
	if m := loadRE.FindStringSubmatch(input); m != nil {
		a, _ := strconv.ParseFloat(m[1], 64)
		b, _ := strconv.ParseFloat(m[2], 64)
		c, _ := strconv.ParseFloat(m[3], 64)
		load = []float64{a, b, c}
	}
	return memTotal, memUsed, memPct, load
}

func TestParseHealthMatchesWholeFileMemoryAndLoadSemantics(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"unwrapped fixture", healthFixtureBlock},
		{"wrapped first memory before later complete reading", "Mem: 39Gi 16Gi\n 8.3Gi\nMem: 39Gi 20Gi 8.3Gi\n"},
		{"memory separators span every line", "Mem:\n39Gi\n16Gi\n8.3Gi\n"},
		{"invalid first memory reading recovers", "Mem: nope\nMem: 39Gi 20Gi 8.3Gi\n"},
		{"overlapping memory marker recovers", "Mem: Mem: 39Gi 20Gi 8.3Gi\n"},
		{"wrapped first load before later complete reading", "1.91\n1.98\n1.75 trailing\n9.99 8.88 7.77\n"},
		{"malformed load candidates recover", "1.0 \n2.0 \nx\n3.0 4.0 5.0\n"},
		{"load ends at EOF", "1.0 2.0 3.0"},
		{"load third capture can be a token prefix", "1.0 2.0 3.0trailing\n"},
		{"timestamp-like line does not block later load", "2026-12-13T08:00:00Z system-health sample\n1.91 1.98 1.75 trailing\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wantMemTotal, wantMemUsed, wantMemPct, wantLoad := referenceMemLoad(tt.input)
			h := parseHealth(strings.NewReader(tt.input))
			if h.MemTotal != wantMemTotal || h.MemUsed != wantMemUsed || h.MemPct != wantMemPct {
				t.Errorf("memory = %q/%q/%d%%, want %q/%q/%d%%", h.MemTotal, h.MemUsed, h.MemPct, wantMemTotal, wantMemUsed, wantMemPct)
			}
			if !reflect.DeepEqual(h.Load, wantLoad) {
				t.Errorf("load = %v, want %v", h.Load, wantLoad)
			}
		})
	}
}

func TestGetHealthRejectsNonRegularLog(t *testing.T) {
	dir := t.TempDir()
	fifo := filepath.Join(dir, "system-health.log")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Fatal(err)
	}
	old := healthLogPath
	healthLogPath = fifo
	t.Cleanup(func() { healthLogPath = old })

	h := GetHealth()
	if h.GPUTotal != 8192 || h.GPUMem != 0 || h.DiskRootPct != 0 || len(h.Load) != 0 {
		t.Fatalf("GetHealth() = %+v, want default health for a FIFO", h)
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

func BenchmarkParseHealthMissingMemory(b *testing.B) {
	block := strings.ReplaceAll(healthFixtureBlock, "8.3Gi", "8.3Xi")
	var input strings.Builder
	for i := 0; i < 1_000; i++ {
		input.WriteString(block)
	}
	log := input.String()

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		parseHealth(strings.NewReader(log))
	}
}
