package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: harness-pipeline <parse-sessions|mine-failures|propose|gate-check|snapshot-log|rollback-log|list-snapshots> [args]")
		return 2
	}

	var err error
	switch args[0] {
	case "parse-sessions":
		if len(args) != 5 {
			err = fmt.Errorf("usage: harness-pipeline parse-sessions <session-dir> <sessions-out> <daily-out> <now>")
		} else {
			err = parseSessions(args[1], args[2], args[3], args[4], stdout)
		}
	case "mine-failures":
		if len(args) != 4 {
			err = fmt.Errorf("usage: harness-pipeline mine-failures <pi-costs> <out-dir> <now>")
		} else {
			err = mineFailures(args[1], args[2], args[3], stdout)
		}
	case "propose":
		if len(args) != 4 {
			err = fmt.Errorf("usage: harness-pipeline propose <failures> <out-dir> <now>")
		} else {
			err = writeProposals(args[1], args[2], args[3], stdout)
		}
	case "gate-check":
		if len(args) != 5 {
			err = fmt.Errorf("usage: harness-pipeline gate-check <proposals> <failures> <out-dir> <now>")
		} else {
			err = checkGates(args[1], args[2], args[3], args[4], stdout)
		}
	case "snapshot-log":
		if len(args) != 5 {
			err = fmt.Errorf("usage: harness-pipeline snapshot-log <timestamp> <label> <name> <snapshot-dir>")
		} else {
			err = appendSnapshot(args[1], args[2], args[3], args[4], stdout)
		}
	case "rollback-log":
		if len(args) != 5 {
			err = fmt.Errorf("usage: harness-pipeline rollback-log <snapshot> <reason> <timestamp> <log-file>")
		} else {
			err = appendRollback(args[1], args[2], args[3], args[4], stdout)
		}
	case "list-snapshots":
		if len(args) != 2 {
			err = fmt.Errorf("usage: harness-pipeline list-snapshots <log-file>")
		} else {
			err = listSnapshots(args[1], stdout)
		}
	default:
		err = fmt.Errorf("unknown subcommand %q", args[0])
	}

	if err != nil {
		fmt.Fprintf(stderr, "harness-pipeline: %v\n", err)
		return 1
	}
	return 0
}

func writeJSONFile(path string, value any) error {
	contents, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	contents = append(contents, '\n')
	return os.WriteFile(path, contents, 0o644)
}

func readJSONFile(path string, target any) error {
	contents, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(contents, target)
}
