package collector

import (
	"bufio"
	"io"
	"os"
	"regexp"
	"strconv"

	"github.com/CR1MS0N-Operator/nightforge/internal/collector/model"
)

// healthLogPath is the path to the system health log file.
var healthLogPath = os.ExpandEnv("$HOME/local-dashboard/logs/system-health.log")

var (
	healthDiskRE = regexp.MustCompile(`(\d+G) total, (\d+G) used, [\d.]+G avail \((\d+)%\)`)
	healthMemRE  = regexp.MustCompile(`Mem:\s+(\d+)Gi?\s+([\d.]+)Gi?\s+([\d.]+)Gi?`)
	healthLoadRE = regexp.MustCompile(`^([\d.]+)\s+([\d.]+)\s+([\d.]+)`)
	healthGPURE  = regexp.MustCompile(`(\d+) MiB, (\d+) MiB`)
)

// GetHealth parses system-health.log and returns structured health data.
// Returns default health if the file is missing or unreadable.
func GetHealth() model.Health {
	f, err := os.Open(healthLogPath)
	if err != nil {
		return defaultHealth()
	}
	defer f.Close()
	return parseHealth(f)
}

func defaultHealth() model.Health {
	return model.Health{GPUTotal: 8192}
}

// parseHealth scans only until the first value for each health field has been
// found. The health patterns cannot match across newlines, so line-oriented
// scanning preserves the same first-match semantics as scanning the whole file
// while keeping large append-only automation logs inexpensive.
func parseHealth(r io.Reader) model.Health {
	h := defaultHealth()
	reader := bufio.NewReader(r)
	diskMatches := make([][]string, 0, 2)
	foundMem := false
	foundLoad := false
	foundGPU := false

	for {
		line, err := reader.ReadString('\n')
		if len(line) > 0 {
			if len(diskMatches) < 2 {
				remaining := 2 - len(diskMatches)
				diskMatches = append(diskMatches, healthDiskRE.FindAllStringSubmatch(line, remaining)...)
			}

			if !foundMem {
				if m := healthMemRE.FindStringSubmatch(line); m != nil {
					total, _ := strconv.ParseFloat(m[1], 64)
					used, _ := strconv.ParseFloat(m[2], 64)
					if total > 0 {
						h.MemPct = int(used/total*100 + 0.5)
					}
					h.MemTotal = m[1] + "G"
					h.MemUsed = m[2] + "G"
					foundMem = true
				}
			}

			if !foundLoad {
				if m := healthLoadRE.FindStringSubmatch(line); m != nil {
					a, _ := strconv.ParseFloat(m[1], 64)
					b, _ := strconv.ParseFloat(m[2], 64)
					c, _ := strconv.ParseFloat(m[3], 64)
					h.Load = []float64{a, b, c}
					foundLoad = true
				}
			}

			if !foundGPU {
				if m := healthGPURE.FindStringSubmatch(line); m != nil {
					h.GPUMem, _ = strconv.Atoi(m[1])
					h.GPUTotal, _ = strconv.Atoi(m[2])
					foundGPU = true
				}
			}
		}

		if err != nil {
			if err != io.EOF {
				return defaultHealth()
			}
			break
		}
		if len(diskMatches) == 2 && foundMem && foundLoad && foundGPU {
			break
		}
	}

	if len(diskMatches) >= 2 {
		h.DiskRootUsed = diskMatches[0][1]
		h.DiskRootFree = diskMatches[0][1]
		h.DiskRootPct, _ = strconv.Atoi(diskMatches[0][3])
		h.DiskHomeUsed = diskMatches[1][1]
		h.DiskHomeFree = diskMatches[1][1]
		h.DiskHomePct, _ = strconv.Atoi(diskMatches[1][3])
	}

	return h
}
