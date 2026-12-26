package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"fiss-lint/internal/linter"
	"fiss-lint/internal/model"
)

const helpText = `fiss-lint - File-based Intellectual Space Standard (FISS) linter

Usage:
  fiss-lint [flags] [path]

Flags:
  -h, --help            Show help and rules summary
  -v, --version         Show version information
      --format string   Output format: text (default) or json
      --strict          Fail with exit code 1 if warnings are detected

FISS Rules Summary:
  FISS-R001  [Error]    Root Structure: The project root MUST contain the FISS/ directory.
  FISS-R002  [Error]    Root Structure: The FISS/ directory MUST contain INDEX.md and BOOTSTRAP.md.
  FISS-R003  [Error]    Navigation: FISS/INDEX.md MUST contain a link targeting BOOTSTRAP.md.
  FISS-R004  [Error]    Navigation: The link to BOOTSTRAP.md MUST have an attached read condition requiring reading before project work.
  FISS-R005  [Error]    Syntax: Every navigation entry in any INDEX.md MUST follow the two-line format (- [Title](path) + Read when:).
  FISS-R006  [Error]    Link Integrity: Every local link in an index MUST resolve to an existing physical .md file or INDEX.md of a composite area; external HTTP(S) links are allowed in two-line format.
  FISS-R007  [Error]    Topology: A composite area MUST contain its own INDEX.md.
  FISS-R008  [Error]    Topology: Every used area MUST be reachable from FISS/INDEX.md through indexes.
  FISS-R009  [Error]    Overrides Entry: If FISS/overrides/ exists, it MUST contain INDEX.md, and FISS/INDEX.md MUST link to it before using any external mechanism (including agent skills).
  FISS-R010  [Error]    Agent Entry: If AGENTS.md exists, it MUST direct agents to FISS/INDEX.md.
  FISS-R011  [Warning]  Standard Reference: FISS/INDEX.md SHOULD contain a reference to the official standard website (https://fiss.vorozhko.ru or GitHub mirror).
  FISS-R012  [Error]    Knowledge Partitioning: FISS/knowledge/ MUST contain strictly subject and/or project areas (directories or subject.md/project.md).
  FISS-R013  [Error]    Human Partitioning: FISS/human/ MUST contain strictly knowledge and/or hmm areas (directories or knowledge.md/hmm.md).
  FISS-R014  [Error]    State Registry: Registries in FISS/state/ MUST be composite areas with INDEX.md or consolidated single files.
  FISS-R015  [Error]    Derivation Syntax: Derived knowledge MUST use Derived from: as a dedicated line/block with Markdown source links (local links MUST resolve).
  FISS-R016  [Error]    HMM Derivation: Every content material in FISS/human/hmm/ MUST be marked with Derived from: (non-Markdown assets via wrapper .md).
  FISS-R017  [Deprecated] Override Routing: Naming skills or external mechanisms in FISS/overrides/ is permitted; grouping by subject is RECOMMENDED for shared rules.
  FISS-R018  [Error]    Handoff Validity: The resolved handoff state artifact MUST declare a valid synchronization state (synchronized, pending, or unresolved) and work item.
`

// Run parses command-line arguments and executes the requested CLI action.
// It returns the process exit code.
func Run(args []string, stdout, stderr io.Writer, info model.BuildInfo) int {
	fs := flag.NewFlagSet("fiss-lint", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var showHelp bool
	var showVersion bool
	var format string
	var strict bool

	fs.BoolVar(&showHelp, "h", false, "Show help and rules summary")
	fs.BoolVar(&showHelp, "help", false, "Show help and rules summary")
	fs.BoolVar(&showVersion, "v", false, "Show version information")
	fs.BoolVar(&showVersion, "version", false, "Show version information")
	fs.StringVar(&format, "format", "text", "Output format: text (default) or json")
	fs.BoolVar(&strict, "strict", false, "Fail with exit code 1 if warnings are detected")

	fs.Usage = func() {
		// Suppress default FlagSet output so we can format help to stdout.
	}

	err := fs.Parse(args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, helpText)
			return 0
		}
		fmt.Fprintf(stderr, "Error: %v\n", err)
		return 2
	}

	if showHelp {
		fmt.Fprint(stdout, helpText)
		return 0
	}

	if showVersion {
		fmt.Fprintf(stdout, "fiss-lint version %s (commit: %s, built: %s)\nBuilt with ღ and FISS (https://fiss.vorozhko.ru)\n", info.Version, info.Commit, info.BuildDate)
		return 0
	}

	if format != "text" && format != "json" {
		fmt.Fprintf(stderr, "Error: invalid format %q, must be \"text\" or \"json\"\n", format)
		return 2
	}

	targetPath := "."
	if fs.NArg() > 0 {
		targetPath = fs.Arg(0)
	}

	l := linter.New()
	report, err := l.Lint(targetPath)
	if err != nil {
		fmt.Fprintf(stderr, "Error: %v\n", err)
		return 1
	}

	var rep Reporter
	switch format {
	case "json":
		rep = NewJSONReporter(info.Version)
	default:
		rep = NewTextReporter()
	}

	if err := rep.Report(report, stdout); err != nil {
		fmt.Fprintf(stderr, "Error: formatting report: %v\n", err)
		return 1
	}

	if report.HasErrors() {
		return 1
	}
	if strict && report.WarningsCount() > 0 {
		return 1
	}

	return 0
}
