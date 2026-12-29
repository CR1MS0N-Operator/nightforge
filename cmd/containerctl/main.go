// containerctl — NightForge rootless Podman profile manager.
//
// Implements the command surface documented in docs/CONTAINER.md and
// docs/CONTAINER-QUICKREF.md: build, build-all, run, export, import,
// list and clean for the offsec-* container profiles. Replaces the former
// Bash implementation of modules/container/scripts/container.sh, which is
// now a thin wrapper around this command.
//
// Usage:
//
//	containerctl <command> [args]
//
// Commands:
//
//	build <profile>    Build one profile (host network for speed)
//	build-all          Build toolbox first, then all derived profiles
//	run <profile>      Run a profile (bridge network, /work mount)
//	export <profile>   Save an image to a tar for air-gapped transfer
//	import <tar>       Load an exported image tar
//	list               List built offsec-* images
//	clean              Remove dangling images
//
// Environment:
//
//	WORK_DIR    Directory mounted at /work for run (default: cwd)
//	EXPORT_DIR  Directory for export archives (default: cwd)
//	NIGHTFORGE_ROOT  Repo root override (default: found from cwd)
package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const version = "0.1.0"

type profileSpec struct {
	Name string
	Caps []string
}

type runOptions struct {
	PidsLimit string
	Ptrace    bool
}

var profileSpecs = map[string]profileSpec{
	"toolbox": {Name: "toolbox"},
	"web":     {Name: "web"},
	"re":      {Name: "re"},
	"ad":      {Name: "ad", Caps: []string{"NET_RAW"}},
}

var profiles = []string{"toolbox", "web", "re", "ad"}

const (
	colorRed    = "\033[0;31m"
	colorGreen  = "\033[0;32m"
	colorYellow = "\033[1;33m"
	colorBlue   = "\033[0;34m"
	colorReset  = "\033[0m"
)

func info(format string, args ...any) {
	fmt.Printf(colorBlue+"[*]"+colorReset+" "+format+"\n", args...)
}
func ok(format string, args ...any) {
	fmt.Printf(colorGreen+"[✓]"+colorReset+" "+format+"\n", args...)
}
func warn(format string, args ...any) {
	fmt.Printf(colorYellow+"[!]"+colorReset+" "+format+"\n", args...)
}
func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, colorRed+"[ERROR]"+colorReset+" "+format+"\n", args...)
}

// callerDir is the directory the user invoked the command from. The
// container.sh wrapper cds into the repo to `go run` the CLI, so it passes
// the original directory through NIGHTFORGE_CALLER_DIR; defaults for
// WORK_DIR and EXPORT_DIR are resolved against it, never the repo root.
func callerDir() string {
	return envOr("NIGHTFORGE_CALLER_DIR", mustGetwd())
}

// displayProg names the CLI in user-facing hints. `go run` would otherwise
// print its temporary build path; the container.sh wrapper sets
// NIGHTFORGE_PROG.
func displayProg() string {
	if p := os.Getenv("NIGHTFORGE_PROG"); p != "" {
		return p
	}
	return "containerctl"
}

func usage() {
	prog := displayProg()
	fmt.Fprintf(os.Stderr, `Usage: %s <command> [args]

Commands:
    build <profile>             Build container image (isolated default build network)
    build-all                   Build toolbox first, then all profiles
    run <profile> [--ptrace]    Run container (bridge network, default-deny caps, --userns=keep-id)
    export <profile>            Save image to a tar for air-gapped transfer
    import <tar>                Load an exported image tar
    list                        List all built images
    clean                       Remove old/dangling images

Profiles:
    toolbox    Base container with core utilities
    web        Web reconnaissance and OSINT
    re         Reverse engineering and exploit development
    ad         Active Directory assessment

Examples:
    %s build-all
    %s build web
    %s run web
    %s export ad
    %s import offsec-ad-%s-$(date +%%Y%%m%%d).tar
    %s list

Environment:
    WORK_DIR       Directory mounted at /work for run (default: current directory)
    EXPORT_DIR     Directory for export archives (default: current directory)
    NIGHTFORGE_ROOT  Repository root (default: located from current directory)
`, prog, prog, prog, prog, prog, prog, version, prog)
}

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		usage()
		return 1
	}

	switch args[0] {
	case "build":
		if len(args) < 2 {
			usage()
			return 1
		}
		return build(args[1])
	case "build-all":
		return buildAll()
	case "run":
		if len(args) < 2 {
			usage()
			return 1
		}
		opts := runOptions{PidsLimit: envOr("NIGHTFORGE_PIDS_LIMIT", "256")}
		for _, extra := range args[2:] {
			switch extra {
			case "--ptrace":
				opts.Ptrace = true
			default:
				fail("Unknown run option: %s", extra)
				return 1
			}
		}
		return runProfile(args[1], opts)
	case "export":
		if len(args) < 2 {
			usage()
			return 1
		}
		return exportImage(args[1])
	case "import":
		if len(args) < 2 {
			usage()
			return 1
		}
		return importImage(args[1])
	case "list":
		return listImages()
	case "clean":
		return cleanImages()
	case "-h", "--help", "help":
		usage()
		return 0
	default:
		usage()
		return 1
	}
}

// repoRoot locates the NightForge checkout: NIGHTFORGE_ROOT if set,
// otherwise the nearest ancestor of the working directory containing
// modules/container.
func repoRoot() (string, error) {
	if root := os.Getenv("NIGHTFORGE_ROOT"); root != "" {
		return root, nil
	}
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if st, err := os.Stat(filepath.Join(dir, "modules", "container")); err == nil && st.IsDir() {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("cannot find NightForge repo root (no modules/container above %s); set NIGHTFORGE_ROOT", mustGetwd())
		}
		dir = parent
	}
}

func mustGetwd() string {
	wd, _ := os.Getwd()
	return wd
}

// absFromCaller resolves p against the caller's directory, so relative
// paths keep their meaning even though the wrapper runs the CLI from the
// repo root. Absolute paths pass through unchanged.
func absFromCaller(p string) string {
	if filepath.IsAbs(p) {
		return filepath.Clean(p)
	}
	return filepath.Join(callerDir(), p)
}

func podman(args ...string) error {
	cmd := exec.Command("podman", args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func podmanOutput(args ...string) (string, error) {
	cmd := exec.Command("podman", args...)
	out, err := cmd.Output()
	return string(out), err
}

func imageName(profile string) string {
	return fmt.Sprintf("localhost/offsec-%s:%s", profile, version)
}

func build(profile string) int {
	root, err := repoRoot()
	if err != nil {
		fail("%v", err)
		return 1
	}
	containerfile := filepath.Join(root, "modules", "container", profile, "Containerfile")
	if _, err := os.Stat(containerfile); err != nil {
		fail("Containerfile not found: %s", containerfile)
		return 1
	}

	image := imageName(profile)
	dateTag := fmt.Sprintf("localhost/offsec-%s:%s", profile, timeNow())

	info("Building %s (%s)...", profile, image)

	args := []string{"build"}
	if profile != "toolbox" {
		// Derived profiles take their base from this ARG so a VERSION bump
		// rebuilds them against the new toolbox, not a stale one.
		args = append(args, "--build-arg",
			fmt.Sprintf("TOOLBOX_IMAGE=containers-storage:localhost/offsec-toolbox:%s", version))
	}
	args = append(args,
		"-f", containerfile,
		"-t", image,
		"-t", dateTag,
		root,
	)

	if err := podman(args...); err != nil {
		fail("Build failed: %v", err)
		return 1
	}
	ok("Built: %s", image)
	ok("Tagged: %s", dateTag)
	return 0
}

func buildAll() int {
	var failed []string
	skipRest := false
	for _, profile := range profiles {
		// Derived profiles build FROM toolbox; without it they would either
		// fail anyway or silently inherit a stale base image.
		if skipRest {
			warn("Skipping %s (toolbox build failed)", profile)
			failed = append(failed, profile)
			continue
		}
		info("Building profile: %s", profile)
		if build(profile) != 0 {
			failed = append(failed, profile)
			if profile == "toolbox" {
				skipRest = true
			}
		}
		fmt.Println()
	}

	if len(failed) > 0 {
		fail("Failed profiles: %s", strings.Join(failed, " "))
		return 1
	}
	ok("All profiles built")
	return 0
}

func timeNow() string { return time.Now().Format("20060102") }

func inEngagementDir() bool {
	// Check the caller's directory, not the process cwd: the wrapper runs
	// the CLI from the repo root.
	wd := callerDir()
	// Matches the former Bash check: cwd is <something>/engage/<name>.
	if filepath.Base(filepath.Dir(wd)) == "engage" {
		return true
	}
	for _, d := range []string{"c2", "recon", "exploit"} {
		if st, err := os.Stat(filepath.Join(wd, d)); err == nil && st.IsDir() {
			return true
		}
	}
	return false
}

func buildRunArgs(profile, workDir string, opts runOptions) ([]string, error) {
	spec, ok := profileSpecs[profile]
	if !ok {
		return nil, fmt.Errorf("unknown container profile %q (supported: %s)", profile, strings.Join(profiles, ", "))
	}
	pidsLimit := strings.TrimSpace(opts.PidsLimit)
	if pidsLimit == "" {
		pidsLimit = "256"
	}
	args := []string{
		"run", "-it", "--rm",
		"--userns=keep-id",
		"--cap-drop=ALL",
		"--security-opt=no-new-privileges:true",
		"--pids-limit=" + pidsLimit,
		"-v", workDir + ":/work:z",
		"-w", "/work",
		"--hostname", "offsec-" + profile,
	}
	for _, capName := range spec.Caps {
		switch capName {
		case "NET_RAW":
			args = append(args, "--cap-add=NET_RAW")
		default:
			args = append(args, "--cap-add="+capName)
		}
	}
	if opts.Ptrace {
		args = append(args, "--cap-add=SYS_PTRACE")
	}
	args = append(args, imageName(profile), "bash", "-l")
	return args, nil
}

func runProfile(profile string, opts runOptions) int {
	if _, ok := profileSpecs[profile]; !ok {
		fail("Unknown profile: %s (supported: %s)", profile, strings.Join(profiles, ", "))
		return 1
	}
	image := imageName(profile)
	if err := podman("image", "exists", image); err != nil {
		fail("Image not found: %s", image)
		info("Build it: %s build %s", displayProg(), profile)
		return 1
	}

	workDir := absFromCaller(envOr("WORK_DIR", callerDir()))
	if !inEngagementDir() {
		warn("Not in an engagement directory")
		info("Current: %s", workDir)
		info("Will mount: %s → /work", workDir)
		fmt.Println()
		info("Recommended:")
		fmt.Println("  1. cd ~/engage/<engagement-name>")
		fmt.Println()
		fmt.Print("Continue? (y/N) ")
		reader := bufio.NewReader(os.Stdin)
		answer, _ := reader.ReadString('\n')
		if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(answer)), "y") {
			return 0
		}
	}

	runArgs, err := buildRunArgs(profile, workDir, opts)
	if err != nil {
		fail("%v", err)
		return 1
	}

	info("Running %s...", profile)
	info("Mount: %s → /work (UID preserved via --userns=keep-id)", workDir)
	info("Network: bridge (isolated, default-deny capabilities)")

	err = podman(runArgs...)
	if err != nil {
		fail("Run failed: %v", err)
		// Propagate the container's exit status so scripts can tell a
		// container failure apart from a Podman startup failure.
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return exitErr.ExitCode()
		}
		return 1
	}
	return 0
}

func exportImage(profile string) int {
	image := imageName(profile)
	if err := podman("image", "exists", image); err != nil {
		fail("Image not found: %s", image)
		info("Build it first: %s build %s", displayProg(), profile)
		return 1
	}

	exportDir := absFromCaller(envOr("EXPORT_DIR", callerDir()))
	if err := os.MkdirAll(exportDir, 0o755); err != nil {
		fail("Cannot create export dir %s: %v", exportDir, err)
		return 1
	}
	out := filepath.Join(exportDir, fmt.Sprintf("offsec-%s-%s-%s.tar", profile, version, timeNow()))

	info("Exporting %s → %s", image, out)

	// Export every tag that actually points at this image (version + the
	// build-day snapshot), so a later-day export keeps the right date tag.
	tags, err := imageTags(image, profile)
	if err != nil {
		fail("Cannot inspect image: %v", err)
		return 1
	}
	if len(tags) == 0 {
		tags = []string{image}
	}

	// Write to a temp file and rename into place: podman save refuses to
	// overwrite an existing archive, and a failed save must not clobber one.
	tmpOut := fmt.Sprintf("%s.tmp.%d", out, os.Getpid())
	args := append([]string{"save", "--format", "docker-archive", "-o", tmpOut}, tags...)
	if err := podman(args...); err != nil {
		_ = os.Remove(tmpOut)
		fail("Export failed: %v", err)
		return 1
	}
	if err := os.Rename(tmpOut, out); err != nil {
		_ = os.Remove(tmpOut)
		fail("Cannot move archive into place: %v", err)
		return 1
	}
	ok("Exported: %s", out)
	info("Import on target: %s import %s", displayProg(), out)
	return 0
}

// imageTags returns the repo tags of the given image that belong to the
// profile, so the archive carries the same names the build assigned.
func imageTags(image, profile string) ([]string, error) {
	prefix := fmt.Sprintf("localhost/offsec-%s:", profile)
	out, err := podmanOutput("image", "inspect", image, "--format", "{{range .RepoTags}}{{println .}}{{end}}")
	if err != nil {
		return nil, err
	}
	var tags []string
	for _, line := range strings.Split(out, "\n") {
		tag := strings.TrimSpace(line)
		if strings.HasPrefix(tag, prefix) {
			tags = append(tags, tag)
		}
	}
	return tags, nil
}

func importImage(tarPath string) int {
	tarPath = absFromCaller(tarPath)
	if st, err := os.Stat(tarPath); err != nil || st.IsDir() {
		fail("Archive not found: %s", tarPath)
		return 1
	}

	info("Importing %s...", tarPath)
	if err := podman("load", "-i", tarPath); err != nil {
		fail("Import failed: %v", err)
		return 1
	}
	ok("Import complete")
	// Listing is informational; an empty result must not fail the import.
	_ = listImages()
	return 0
}

func listImages() int {
	info("Container images:")
	out, err := podmanOutput("images")
	if err != nil {
		fail("podman images failed: %v", err)
		return 1
	}
	for _, line := range strings.Split(out, "\n") {
		for _, profile := range profiles {
			if strings.Contains(line, "offsec-"+profile) {
				fmt.Println(line)
				break
			}
		}
	}
	return 0
}

func cleanImages() int {
	warn("Cleaning...")
	if err := podman("image", "prune", "-f"); err != nil {
		fail("Clean failed: %v", err)
		return 1
	}
	ok("Done")
	return 0
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
