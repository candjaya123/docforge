package cli

import (
	"docforge/internal/context"
	"docforge/internal/document"
	"docforge/internal/platform"
	"docforge/internal/project"
	"docforge/internal/qc"
	"docforge/internal/server"
	"docforge/internal/validation"
	"docforge/internal/workflow"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/user"
	"path/filepath"
	"strings"
	"time"
)

const docsUsage = "Usage:\n  docforge docs get KIND --project PATH [--json]\n  docforge docs validate --project PATH --target KIND|ALL --json\n  docforge docs diff KIND --project PATH --stdin\n  docforge docs write KIND --project PATH --expect-hash HASH (candidate from stdin)\n  docforge docs sync KIND --project PATH --expect-hash HASH --stdin\n  docforge docs approve KIND --project PATH --scope SCOPE --expect-hash HASH"

type envelope struct {
	SchemaVersion int `json:"schema_version"`
	Data          any `json:"data"`
	Diagnostics   any `json:"diagnostics"`
}

var Version = "dev"

func Run(args []string, stdout, stderr io.Writer) int {
	return RunIO(args, os.Stdin, stdout, stderr)
}

func RunIO(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" || args[0] == "help" {
		fmt.Fprintln(stdout, "Usage: docforge <command> [options]\nCommands: version, doctor, init, register, projects list|relink, docs get|validate|diff|write|approve|sync, context, status, impact, qc coverage|record, serve")
		return 0
	}
	switch args[0] {
	case "version":
		fmt.Fprintln(stdout, "docforge "+Version)
		return 0
	case "doctor":
		if len(args) != 2 || args[1] != "--json" {
			fmt.Fprintln(stderr, "doctor currently requires --json")
			return 2
		}
		if err := json.NewEncoder(stdout).Encode(envelope{SchemaVersion: 1, Data: map[string]any{"status": "preview", "version": Version, "local_only": true, "dashboard_embedded": true}, Diagnostics: []any{}}); err != nil {
			fmt.Fprintln(stderr, err)
			return 5
		}
		return 0
	case "init":
		return runInit(args[1:], stdout, stderr)
	case "register":
		return runRegister(args[1:], stdout, stderr)
	case "projects":
		return runProjects(args[1:], stdout, stderr)
	case "docs":
		return runDocs(args[1:], stdin, stdout, stderr)
	case "context":
		return runContext(args[1:], stdout, stderr)
	case "status":
		return runStatus(args[1:], stdout, stderr)
	case "qc":
		return runQC(args[1:], stdin, stdout, stderr)
	case "serve":
		return runServe(args[1:], stdout, stderr)
	case "impact":
		return runImpact(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "unknown command: %s\n", args[0])
		return 2
	}
}

func runServe(args []string, stdout, stderr io.Writer) int {
	if len(args) != 4 || args[0] != "--bind" || args[2] != "--port" {
		fmt.Fprintln(stderr, "usage: docforge serve --bind 127.0.0.1 --port PORT")
		return 2
	}
	ip := net.ParseIP(args[1])
	if ip == nil || !ip.IsLoopback() {
		fmt.Fprintln(stderr, "server bind must be loopback")
		return 4
	}
	addr := net.JoinHostPort(args[1], args[3])
	registry, err := userRegistry()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 5
	}
	srv := &http.Server{Addr: addr, Handler: server.New(registry).Handler(), ReadHeaderTimeout: 5 * time.Second, MaxHeaderBytes: 16 << 10}
	fmt.Fprintf(stdout, "DocForge listening at http://%s\n", addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		fmt.Fprintln(stderr, err)
		return 5
	}
	return 0
}

func runQC(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	coverageJSON := len(args) == 4 && args[0] == "coverage" && args[1] == "--project" && args[2] != "" && args[3] == "--json"
	coverageDefault := len(args) == 3 && args[0] == "coverage" && args[1] == "--project" && args[2] != ""
	if coverageJSON || coverageDefault {
		root, err := project.Resolve(args[2])
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 4
		}
		prd, err := platform.Read(root, "PRD")
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 5
		}
		qcDoc, err := platform.Read(root, "QC")
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 5
		}
		m, err := qc.Coverage(string(prd), string(qcDoc))
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return printEnvelope(stdout, stderr, m, 0)
	}
	if len(args) == 8 && args[0] == "record" && args[1] == "--project" && args[3] == "--case" && args[5] == "--expect-hash" && args[7] == "--stdin" {
		root, err := project.Resolve(args[2])
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 4
		}
		raw, err := io.ReadAll(io.LimitReader(stdin, 1<<20+1))
		if err != nil || len(raw) > 1<<20 {
			fmt.Fprintln(stderr, "record input invalid or oversized")
			return 2
		}
		if err := qc.Record(root, args[4], args[6], raw); err != nil {
			fmt.Fprintln(stderr, err)
			if strings.Contains(err.Error(), "stale") || strings.Contains(err.Error(), "locked") {
				return 3
			}
			return 1
		}
		fmt.Fprintln(stdout, "QC result recorded")
		return 0
	}
	fmt.Fprintln(stderr, "usage: docforge qc coverage --project PATH | qc record --project PATH --case TC-ID --expect-hash HASH --stdin")
	return 2
}

func runContext(args []string, stdout, stderr io.Writer) int {
	if len(args) != 5 || args[0] != "--project" || args[2] != "--scope" || args[4] != "--json" {
		fmt.Fprintln(stderr, "usage: docforge context --project PATH --scope SCOPE --json")
		return 2
	}
	root, err := project.Resolve(args[1])
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 4
	}
	body, err := context.Read(root, args[3])
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return printEnvelope(stdout, stderr, map[string]string{"context": body}, 0)
}

func runStatus(args []string, stdout, stderr io.Writer) int {
	if len(args) != 3 || args[0] != "--project" || args[2] != "--json" {
		fmt.Fprintln(stderr, "usage: docforge status --project PATH --json")
		return 2
	}
	root, err := project.Resolve(args[1])
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 4
	}
	return printEnvelope(stdout, stderr, workflow.Inspect(root), 0)
}

func runDocs(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if (len(args) == 1 && args[0] == "--help") || (len(args) > 1 && args[1] == "--help") {
		fmt.Fprintln(stdout, docsUsage)
		return 0
	}
	if len(args) < 4 {
		fmt.Fprintln(stderr, docsUsage)
		return 2
	}
	if args[0] == "get" && len(args) == 5 && args[2] == "--project" && args[4] == "--json" {
		kind := args[1]
		if !validKind(kind) {
			fmt.Fprintln(stderr, "unknown document kind")
			return 2
		}
		root, err := project.Resolve(args[3])
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 4
		}
		body, err := platform.Read(root, kind)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 5
		}
		parsed, err := document.Parse(kind, body)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return printEnvelope(stdout, stderr, map[string]any{"kind": kind, "hash": platform.Hash(body), "status": parsed.Status, "content": string(body)}, 0)
	}
	if args[0] == "get" && len(args) == 4 && args[2] == "--project" {
		kind := args[1]
		if !validKind(kind) {
			fmt.Fprintln(stderr, "unknown document kind")
			return 2
		}
		root, err := project.Resolve(args[3])
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 4
		}
		body, err := platform.Read(root, kind)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 5
		}
		if _, err := document.Parse(kind, body); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		_, err = stdout.Write(body)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 5
		}
		return 0
	}
	if args[0] == "validate" && len(args) == 6 && args[1] == "--project" && args[3] == "--target" && args[5] == "--json" {
		root, err := project.Resolve(args[2])
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 4
		}
		kinds := []string{args[4]}
		if args[4] == "ALL" {
			kinds = []string{"PRD", "TDD", "INFRA", "TASKS", "QC"}
		}
		results := make(map[string]string)
		crossDiagnostics := []string{}
		invalid := false
		for _, kind := range kinds {
			if !validKind(kind) {
				fmt.Fprintln(stderr, "unknown document kind")
				return 2
			}
			body, err := platform.Read(root, kind)
			if os.IsNotExist(err) {
				results[kind] = "ABSENT"
				continue
			}
			if err != nil {
				fmt.Fprintln(stderr, err)
				return 5
			}
			if _, err := document.Parse(kind, body); err != nil {
				results[kind] = err.Error()
				invalid = true
			} else {
				results[kind] = "VALID"
			}
		}
		code := 0
		if invalid {
			code = 1
		}
		cross, err := validation.Project(root)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 5
		}
		for _, diagnostic := range cross {
			crossDiagnostics = append(crossDiagnostics, diagnostic)
			invalid = true
			code = 1
		}
		return printEnvelopeWithDiagnostics(stdout, stderr, results, crossDiagnostics, code)
	}
	if args[0] == "write" && len(args) == 6 && args[2] == "--project" && args[4] == "--expect-hash" {
		kind, rootPath, expected := args[1], args[3], args[5]
		if !validKind(kind) {
			fmt.Fprintln(stderr, "unknown document kind")
			return 2
		}
		root, err := project.Resolve(rootPath)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 4
		}
		candidate, err := io.ReadAll(io.LimitReader(stdin, 8<<20+1))
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 5
		}
		if len(candidate) > 8<<20 {
			fmt.Fprintln(stderr, "candidate exceeds 8 MiB")
			return 2
		}
		if err := platform.Write(root, kind, expected, candidate); err != nil {
			if strings.Contains(err.Error(), "stale hash") || strings.Contains(err.Error(), "locked") {
				fmt.Fprintln(stderr, err)
				return 3
			}
			if strings.Contains(err.Error(), "candidate invalid") {
				fmt.Fprintln(stderr, err)
				return 1
			}
			fmt.Fprintln(stderr, err)
			return 5
		}
		written, err := platform.Read(root, kind)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 5
		}
		fmt.Fprintln(stdout, platform.Hash(written))
		return 0
	}
	if args[0] == "sync" && len(args) == 7 && args[2] == "--project" && args[4] == "--expect-hash" && args[6] == "--stdin" {
		kind := args[1]
		if !validKind(kind) || kind == "PRD" {
			fmt.Fprintln(stderr, "sync requires a derived document kind")
			return 2
		}
		root, err := project.Resolve(args[3])
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 4
		}
		candidate, err := io.ReadAll(io.LimitReader(stdin, 8<<20+1))
		if err != nil || len(candidate) > 8<<20 {
			fmt.Fprintln(stderr, "candidate read failed or oversized")
			return 2
		}
		var syncErr error
		if kind == "QC" {
			syncErr = qc.Sync(root, args[5], candidate)
		} else {
			prd, readErr := platform.Read(root, "PRD")
			if readErr != nil {
				syncErr = readErr
			} else {
				syncErr = platform.WriteRefreshingDependenciesForPRD(root, kind, args[5], platform.Hash(prd), candidate)
			}
		}
		if err := syncErr; err != nil {
			fmt.Fprintln(stderr, err)
			if strings.Contains(err.Error(), "stale") || strings.Contains(err.Error(), "locked") {
				return 3
			}
			return 1
		}
		written, err := platform.Read(root, kind)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 5
		}
		fmt.Fprintln(stdout, platform.Hash(written))
		return 0
	}
	if args[0] == "approve" && len(args) == 8 && args[2] == "--project" && args[4] == "--scope" && args[6] == "--expect-hash" {
		kind := args[1]
		if !validKind(kind) {
			fmt.Fprintln(stderr, "unknown document kind")
			return 2
		}
		root, err := project.Resolve(args[3])
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 4
		}
		actor := "local-user"
		if u, e := user.Current(); e == nil && u.Username != "" {
			actor = u.Username
		}
		if err := workflow.Approve(root, kind, args[5], actor, args[7]); err != nil {
			fmt.Fprintln(stderr, err)
			if strings.Contains(err.Error(), "stale") {
				return 3
			}
			return 1
		}
		fmt.Fprintln(stdout, "approval recorded")
		return 0
	}
	if args[0] == "diff" && len(args) == 5 && args[2] == "--project" && args[4] == "--stdin" {
		kind := args[1]
		if !validKind(kind) {
			fmt.Fprintln(stderr, "unknown document kind")
			return 2
		}
		root, err := project.Resolve(args[3])
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 4
		}
		current, readErr := platform.Read(root, kind)
		currentMissing := os.IsNotExist(readErr)
		if readErr != nil && !currentMissing {
			fmt.Fprintln(stderr, readErr)
			return 5
		}
		candidate, err := io.ReadAll(io.LimitReader(stdin, 8<<20+1))
		if err != nil || len(candidate) > 8<<20 {
			fmt.Fprintln(stderr, "candidate read failed or exceeds 8 MiB")
			return 2
		}
		if _, err := document.Parse(kind, candidate); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if currentMissing {
			fmt.Fprintf(stdout, "CURRENT ABSENT\nCANDIDATE %s\n%s", platform.Hash(candidate), candidate)
		} else {
			fmt.Fprintf(stdout, "CURRENT %s\n%s\nCANDIDATE %s\n%s", platform.Hash(current), current, platform.Hash(candidate), candidate)
		}
		return 0
	}
	fmt.Fprintln(stderr, "invalid docs command")
	return 2
}

func runImpact(args []string, stdout, stderr io.Writer) int {
	if len(args) != 3 || args[0] != "--project" || args[2] != "--json" {
		fmt.Fprintln(stderr, "usage: docforge impact --project PATH --json")
		return 2
	}
	root, err := project.Resolve(args[1])
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 4
	}
	items := workflow.Impact(root)
	return printEnvelope(stdout, stderr, items, 0)
}

func validKind(kind string) bool {
	return kind == "PRD" || kind == "TDD" || kind == "INFRA" || kind == "TASKS" || kind == "QC"
}
func printEnvelope(stdout, stderr io.Writer, data any, code int) int {
	return printEnvelopeWithDiagnostics(stdout, stderr, data, []string{}, code)
}
func printEnvelopeWithDiagnostics(stdout, stderr io.Writer, data any, diagnostics any, code int) int {
	if err := json.NewEncoder(stdout).Encode(envelope{SchemaVersion: 1, Data: data, Diagnostics: diagnostics}); err != nil {
		fmt.Fprintln(stderr, err)
		return 5
	}
	return code
}

func runInit(args []string, stdout, stderr io.Writer) int {
	if len(args) != 4 || args[0] != "--parent" || args[2] != "--name" {
		fmt.Fprintln(stderr, "usage: docforge init --parent PATH --name NAME")
		return 2
	}
	root := filepath.Join(args[1], args[3])
	id, err := project.Init(root, args[3])
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 5
	}
	registry, err := userRegistry()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 5
	}
	if err := registry.Register(root); err != nil {
		fmt.Fprintln(stderr, err)
		return 3
	}
	fmt.Fprintf(stdout, "project %s initialized at %s\n", id, root)
	return 0
}

func runRegister(args []string, stdout, stderr io.Writer) int {
	if len(args) != 2 || args[0] != "--project" {
		fmt.Fprintln(stderr, "usage: docforge register --project PATH")
		return 2
	}
	root, err := filepath.Abs(args[1])
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 5
	}
	if _, err := project.Init(root, filepath.Base(root)); err != nil {
		fmt.Fprintln(stderr, err)
		return 5
	}
	registry, err := userRegistry()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 5
	}
	if err := registry.Register(root); err != nil {
		fmt.Fprintln(stderr, err)
		return 3
	}
	fmt.Fprintf(stdout, "project registered: %s\n", root)
	return 0
}

func userRegistry() (project.Registry, error) {
	config, err := os.UserConfigDir()
	if err != nil {
		return project.Registry{}, err
	}
	return project.Registry{Path: filepath.Join(config, "docforge", "registry.json")}, nil
}

func runProjects(args []string, stdout, stderr io.Writer) int {
	registry, err := userRegistry()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 5
	}
	if len(args) == 2 && args[0] == "list" && args[1] == "--json" {
		entries, err := registry.List()
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 5
		}
		if err := json.NewEncoder(stdout).Encode(envelope{SchemaVersion: 1, Data: entries, Diagnostics: []any{}}); err != nil {
			fmt.Fprintln(stderr, err)
			return 5
		}
		return 0
	}
	if len(args) == 5 && args[0] == "relink" && args[1] == "--id" && args[3] == "--path" {
		if err := registry.Relink(args[2], args[4]); err != nil {
			fmt.Fprintln(stderr, err)
			return 3
		}
		fmt.Fprintln(stdout, "project path updated")
		return 0
	}
	fmt.Fprintln(stderr, "usage: docforge projects list --json | projects relink --id UUID --path PATH")
	return 2
}
