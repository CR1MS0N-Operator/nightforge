package collector

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/CR1MS0N-Operator/nightforge/internal/collector/model"
)

// healthLogPath is the path to the system health log file.
var healthLogPath = func() string {
	if dir := os.Getenv("NIGHTFORGE_LOG_DIR"); dir != "" {
		return filepath.Join(dir, "system-health.log")
	}
	return os.ExpandEnv("$HOME/local-dashboard/logs/system-health.log")
}()

var (
	healthDiskRE = regexp.MustCompile(`([\d.]+G) total, ([\d.]+G) used, ([\d.]+G) avail \((\d+)%\)`)
	healthGPURE  = regexp.MustCompile(`(\d+) MiB, (\d+) MiB`)
)

// GetHealth parses system-health.log and returns structured health data.
// Returns default health if the file is missing or unreadable.
func GetHealth() model.Health {
	info, err := os.Lstat(healthLogPath)
	if err != nil || !info.Mode().IsRegular() {
		return defaultHealth()
	}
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

func isHealthSpace(c byte) bool {
	switch c {
	case ' ', '\t', '\n', '\f', '\r':
		return true
	}
	return false
}

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

func isDigitOrDot(c byte) bool {
	return isDigit(c) || c == '.'
}

func validNumericToken(token string, allowDots bool) bool {
	if token == "" {
		return false
	}
	for i := 0; i < len(token); i++ {
		if allowDots {
			if !isDigitOrDot(token[i]) {
				return false
			}
		} else if !isDigit(token[i]) {
			return false
		}
	}
	return true
}

func numericPrefix(token string) (string, bool) {
	end := 0
	for end < len(token) && isDigitOrDot(token[end]) {
		end++
	}
	if end == 0 {
		return "", false
	}
	return token[:end], true
}

func memFullUnit(token string, allowDots bool) (string, bool) {
	var value string
	if strings.HasSuffix(token, "Gi") {
		value = token[:len(token)-2]
	} else if strings.HasSuffix(token, "G") {
		value = token[:len(token)-1]
	} else {
		return "", false
	}
	if !validNumericToken(value, allowDots) {
		return "", false
	}
	return value, true
}

func memFinalUnit(token string) (string, bool) {
	value, ok := numericPrefix(token)
	if !ok || len(value) == len(token) || token[len(value)] != 'G' {
		return "", false
	}
	return value, true
}

type healthToken struct {
	text      string
	lineStart bool
}

type healthMemFields struct {
	total string
	used  string
	avail string
}

type healthLoadFields struct {
	first  string
	second string
	third  string
}

// memFieldsFromWindow preserves the whole-file semantics of
// `Mem:\s+(\d+)Gi?\s+([\d.]+)Gi?\s+([\d.]+)Gi?`. Every required separator is
// whitespace, so a valid reading is four consecutive whitespace-delimited
// tokens even when those tokens are on different lines.
func memFieldsFromWindow(window []healthToken) (healthMemFields, bool) {
	if len(window) != 4 || !strings.HasSuffix(window[0].text, "Mem:") {
		return healthMemFields{}, false
	}
	total, ok := memFullUnit(window[1].text, false)
	if !ok {
		return healthMemFields{}, false
	}
	used, ok := memFullUnit(window[2].text, true)
	if !ok {
		return healthMemFields{}, false
	}
	avail, ok := memFinalUnit(window[3].text)
	if !ok {
		return healthMemFields{}, false
	}
	return healthMemFields{total: total, used: used, avail: avail}, true
}

// loadFieldsFromWindow preserves the whole-file semantics of
// `(?m)^([\d.]+)\s+([\d.]+)\s+([\d.]+)`. The first token must begin exactly
// at a line boundary; separators may cross newlines, and the final capture
// may be a prefix of its token.
func loadFieldsFromWindow(window []healthToken) (healthLoadFields, bool) {
	if len(window) != 3 || !window[0].lineStart {
		return healthLoadFields{}, false
	}
	if !validNumericToken(window[0].text, true) || !validNumericToken(window[1].text, true) {
		return healthLoadFields{}, false
	}
	third, ok := numericPrefix(window[2].text)
	if !ok {
		return healthLoadFields{}, false
	}
	return healthLoadFields{first: window[0].text, second: window[1].text, third: third}, true
}

func applyHealthMem(h *model.Health, m healthMemFields) {
	total, _ := strconv.ParseFloat(m.total, 64)
	used, _ := strconv.ParseFloat(m.used, 64)
	if total > 0 {
		h.MemPct = int(used/total*100 + 0.5)
	}
	h.MemTotal = m.total + "G"
	h.MemUsed = m.used + "G"
}

func applyHealthLoad(h *model.Health, m healthLoadFields) {
	a, _ := strconv.ParseFloat(m.first, 64)
	b, _ := strconv.ParseFloat(m.second, 64)
	c, _ := strconv.ParseFloat(m.third, 64)
	h.Load = []float64{a, b, c}
}

func pushHealthToken(window []healthToken, token healthToken, size int) []healthToken {
	if len(window) < size {
		return append(window, token)
	}
	copy(window, window[1:])
	window[size-1] = token
	return window
}

func scanHealthTokens(line string, yield func(token healthToken)) {
	start := -1
	for i := 0; i <= len(line); i++ {
		if i < len(line) && !isHealthSpace(line[i]) {
			if start == -1 {
				start = i
			}
			continue
		}
		if start != -1 {
			yield(healthToken{text: line[start:i], lineStart: start == 0})
			start = -1
		}
	}
}

// parseHealth scans only until the first value for each health field has been
// found. Disk and GPU patterns cannot match across newlines and are scanned
// line-by-line; memory and load use small sliding token windows so whitespace
// in their readings can cross newlines exactly as the former whole-file
// regexes allowed, without retaining the whole append-only log.
func parseHealth(r io.Reader) model.Health {
	h := defaultHealth()
	reader := bufio.NewReader(r)
	diskMatches := make([][]string, 0, 2)
	foundMem := false
	foundLoad := false
	foundGPU := false
	memWindow := make([]healthToken, 0, 4)
	loadWindow := make([]healthToken, 0, 3)

	for {
		line, err := reader.ReadString('\n')
		if len(line) > 0 {
			if len(diskMatches) < 2 {
				remaining := 2 - len(diskMatches)
				diskMatches = append(diskMatches, healthDiskRE.FindAllStringSubmatch(line, remaining)...)
			}

			if !foundGPU {
				if m := healthGPURE.FindStringSubmatch(line); m != nil {
					h.GPUMem, _ = strconv.Atoi(m[1])
					h.GPUTotal, _ = strconv.Atoi(m[2])
					foundGPU = true
				}
			}

			if !foundMem || !foundLoad {
				scanHealthTokens(line, func(token healthToken) {
					if !foundMem {
						memWindow = pushHealthToken(memWindow, token, 4)
						if m, ok := memFieldsFromWindow(memWindow); ok {
							applyHealthMem(&h, m)
							foundMem = true
						}
					}
					if !foundLoad {
						loadWindow = pushHealthToken(loadWindow, token, 3)
						if m, ok := loadFieldsFromWindow(loadWindow); ok {
							applyHealthLoad(&h, m)
							foundLoad = true
						}
					}
				})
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
		h.DiskRootUsed = diskMatches[0][2]
		h.DiskRootFree = diskMatches[0][3]
		h.DiskRootPct, _ = strconv.Atoi(diskMatches[0][4])
		h.DiskHomeUsed = diskMatches[1][2]
		h.DiskHomeFree = diskMatches[1][3]
		h.DiskHomePct, _ = strconv.Atoi(diskMatches[1][4])
	}

	return h
}
