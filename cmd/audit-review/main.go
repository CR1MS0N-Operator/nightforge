// audit-review lets a small local model review an auditctl run at the same
// quality every time. Everything except the per-finding judgement is done
// here, deterministically:
//
//	kit      split a report into small per-check chunks with a fixed prompt
//	label    send each chunk to an OpenAI-compatible endpoint (temperature 0,
//	         pinned seed) and parse one label per finding
//	assemble write the reviewer report: coverage matrix, class exhaustion,
//	         new and resolved items, labels with reasons, unlabeled findings
//	score    compare two label sets (e.g. a small model against a reference)
//
// The model never sees more than one chunk and never writes report
// structure, so a 2B model and a frontier model produce the same report
// shape and differ only in labels, which score measures.
package main

import (
	"fmt"
	"io"
	"os"
)

const version = "0.1.0"

func main() {
	os.Exit(dispatch(os.Args[1:], os.Getenv, os.Stdout, os.Stderr))
}

func dispatch(args []string, getenv func(string) string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		usage(stderr)
		return 2
	}
	switch args[0] {
	case "kit":
		return cmdKit(args[1:], getenv, stdout, stderr)
	case "label":
		return cmdLabel(args[1:], getenv, stdout, stderr)
	case "assemble":
		return cmdAssemble(args[1:], getenv, stdout, stderr)
	case "score":
		return cmdScore(args[1:], stdout, stderr)
	case "version", "--version", "-version":
		fmt.Fprintln(stdout, "audit-review", version)
		return 0
	}
	usage(stderr)
	return 2
}

func usage(w io.Writer) {
	fmt.Fprintln(w, `usage: audit-review <command> [flags]
  kit       --report latest.json [--diff diff.json] [--out DIR] [--chunk N]
  label     --kit DIR --model M [--endpoint URL] [--seed N] [--key-file F]
  assemble  --kit DIR [--labels FILE] [--out FILE]
  score     --labels FILE --reference FILE
  version`)
}
