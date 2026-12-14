package collector

import (
	"bufio"
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func scanForwardLines(data string) []string {
	scanner := bufio.NewScanner(strings.NewReader(data))
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines
}

func TestScanLinesBackwardMatchesScanLines(t *testing.T) {
	longLine := strings.Repeat("x", backwardScanChunkSize+123)
	inputs := []string{
		"",
		"one",
		"one\n",
		"one\ntwo",
		"one\ntwo\n",
		"\n",
		"\n\n",
		"\nabc",
		"a\n\nb",
		"a\r\nb\r\n",
		"no newline at end\r",
		longLine + "\nshort\n",
	}

	for _, input := range inputs {
		forward := scanForwardLines(input)
		want := make([]string, 0, len(forward))
		for i := len(forward) - 1; i >= 0; i-- {
			want = append(want, forward[i])
		}

		var got []string
		err := scanLinesBackward(bytes.NewReader([]byte(input)), int64(len(input)), func(line string) bool {
			got = append(got, line)
			return true
		})
		if err != nil {
			t.Fatalf("scanLinesBackward(%q): %v", input[:min(len(input), 30)], err)
		}
		if strings.Join(got, "\x00") != strings.Join(want, "\x00") {
			t.Errorf("scanLinesBackward(%q) = %#v, want %#v", input[:min(len(input), 30)], got, want)
		}
	}
}

func TestScanLinesBackwardStopsEarly(t *testing.T) {
	var got []string
	err := scanLinesBackward(bytes.NewReader([]byte("one\ntwo\nthree\n")), int64(len("one\ntwo\nthree\n")), func(line string) bool {
		got = append(got, line)
		return len(got) < 2
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(got, ",") != "three,two" {
		t.Fatalf("got %#v, want newest two lines", got)
	}
}

func TestGetLogLinesReturnsTailInForwardOrder(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "large.log")
	var input strings.Builder
	for i := 0; i < 1000; i++ {
		input.WriteString("line ")
		input.WriteString(strconv.Itoa(i))
		input.WriteByte('\n')
	}
	if err := os.WriteFile(path, []byte(input.String()), 0644); err != nil {
		t.Fatal(err)
	}

	got, err := GetLogLines(path, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 10 {
		t.Fatalf("len(GetLogLines) = %d, want 10", len(got))
	}
	for i, line := range got {
		want := "line " + strconv.Itoa(990+i)
		if line != want {
			t.Errorf("line %d = %q, want %q", i, line, want)
		}
	}
}

func useLogsDir(t *testing.T, dir string) {
	t.Helper()
	old := logsDir
	logsDir = dir
	t.Cleanup(func() { logsDir = old })
}

func TestGetTasksFindsCompletionOutsideStatusTail(t *testing.T) {
	dir := t.TempDir()
	useLogsDir(t, dir)

	var input strings.Builder
	input.WriteString("[2026-12-06 04:00:00] — Complete\n")
	for i := 0; i < 100; i++ {
		input.WriteString("routine line\n")
	}
	if err := os.WriteFile(filepath.Join(dir, "ext-update.log"), []byte(input.String()), 0644); err != nil {
		t.Fatal(err)
	}

	tasks := GetTasks()
	if len(tasks) == 0 {
		t.Fatal("GetTasks returned no tasks")
	}
	if tasks[0].LastRun != "[2026-12-06 04:00:00] — Complete" {
		t.Errorf("LastRun = %q, want completion marker", tasks[0].LastRun)
	}
}

func TestGetTasksUsesOnlyLastFiftyLinesForStatus(t *testing.T) {
	dir := t.TempDir()
	useLogsDir(t, dir)

	var input strings.Builder
	input.WriteString("Error outside the status tail\n")
	for i := 0; i < 60; i++ {
		input.WriteString("routine line\n")
	}
	input.WriteString("up to date\n")
	input.WriteString("[2026-12-06 04:00:00] — Complete\n")
	if err := os.WriteFile(filepath.Join(dir, "ext-update.log"), []byte(input.String()), 0644); err != nil {
		t.Fatal(err)
	}

	tasks := GetTasks()
	if len(tasks) == 0 {
		t.Fatal("GetTasks returned no tasks")
	}
	if tasks[0].Status != "ok" {
		t.Errorf("Status = %q, want ok; errors older than 50 lines must not affect status", tasks[0].Status)
	}
}

func benchmarkLargeLog(b *testing.B, lines int) string {
	dir := b.TempDir()
	path := filepath.Join(dir, "large.log")
	var input strings.Builder
	for i := 0; i < lines; i++ {
		input.WriteString("[2026-12-06 04:00:00] routine automation log line with representative payload\n")
	}
	input.WriteString("up to date\n")
	input.WriteString("[2026-12-06 04:59:59] — Complete\n")
	if err := os.WriteFile(path, []byte(input.String()), 0644); err != nil {
		b.Fatal(err)
	}
	return path
}

func BenchmarkGetLogLines(b *testing.B) {
	path := benchmarkLargeLog(b, 100000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := GetLogLines(path, 200); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkGetTasks(b *testing.B) {
	path := benchmarkLargeLog(b, 100000)
	dir := filepath.Dir(path)
	old := logsDir
	logsDir = dir
	b.Cleanup(func() { logsDir = old })
	for _, name := range []string{"system-health.log", "file-org.log", "port-monitor.log"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("up to date\n"), 0644); err != nil {
			b.Fatal(err)
		}
	}
	if err := os.Rename(path, filepath.Join(dir, "ext-update.log")); err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = GetTasks()
	}
}

func TestGetLogLinesScansOnlyBoundedTail(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "huge-line.log")
	hugeLine := strings.Repeat("x", int(maxLogScanBytes)+1024)
	if err := os.WriteFile(path, []byte(hugeLine), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := GetLogLines(path, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("len(GetLogLines) = %d, want 1", len(got))
	}
	if int64(len(got[0])) > maxLogScanBytes {
		t.Fatalf("returned line length = %d, want bounded by %d", len(got[0]), maxLogScanBytes)
	}
}

func TestGetLogFilesRejectsSymlinks(t *testing.T) {
	dir := t.TempDir()
	old := logsDir
	logsDir = dir
	t.Cleanup(func() { logsDir = old })

	if err := os.WriteFile(filepath.Join(dir, "real.log"), []byte("ok\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "outside.log")
	if err := os.WriteFile(outside, []byte("secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "linked.log")); err != nil {
		t.Fatal(err)
	}

	files, err := GetLogFiles()
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || files[0].Name != "real.log" {
		t.Fatalf("files = %+v, want only real.log", files)
	}
}
