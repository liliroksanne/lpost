// Package controllers implements headless CLI subcommands with structured JSON output and Phase 1/2 parity.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package controllers

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"lpost/internal/models"
	"lpost/internal/services"
)

// CLIController dispatches headless CLI commands outputting structured JSON for scripting and AI agents.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type CLIController struct {
	out              io.Writer
	errOut           io.Writer
	projectService   *services.ProjectService
	apiService       *services.APIService
	flowService      *services.FlowService
	stressService    *services.StressService
	dbPromptService  *services.DBPromptService
	cloudSyncService *services.CloudSyncService
	configService    *services.ConfigService
	localeService    *services.LocaleService
	logger           *services.LoggerService
}

// NewCLIController constructs a CLIController writing JSON responses to out and errors to errOut.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func NewCLIController(
	out io.Writer,
	errOut io.Writer,
	projectService *services.ProjectService,
	apiService *services.APIService,
	flowService *services.FlowService,
	stressService *services.StressService,
	dbPromptService *services.DBPromptService,
	cloudSyncService *services.CloudSyncService,
	configService *services.ConfigService,
	localeService *services.LocaleService,
	logger *services.LoggerService,
) *CLIController {
	return &CLIController{
		out:              out,
		errOut:           errOut,
		projectService:   projectService,
		apiService:       apiService,
		flowService:      flowService,
		stressService:    stressService,
		dbPromptService:  dbPromptService,
		cloudSyncService: cloudSyncService,
		configService:    configService,
		localeService:    localeService,
		logger:           logger,
	}
}

// Execute parses and executes a CLI subcommand, returning a process exit code.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (c *CLIController) Execute(args []string) int {
	if len(args) == 0 {
		return c.printHelp()
	}

	cmd := strings.ToLower(strings.TrimSpace(args[0]))
	rest := args[1:]

	switch cmd {
	case "help", "-h", "--help":
		return c.printHelp()
	case "version", "-v", "--version":
		return c.writeJSON(map[string]any{
			"name":    models.AppName,
			"version": models.AppVersion,
			"owner":   models.AppOwner,
			"phase":   5,
		})
	case "init":
		return c.cmdInit(rest)
	case "config":
		return c.cmdConfig(rest)
	case "locale":
		return c.cmdLocale(rest)
	case "projects":
		return c.cmdProjects(rest)
	case "env":
		return c.cmdEnv(rest)
	case "api":
		return c.cmdAPI(rest)
	case "run":
		return c.cmdRun(rest)
	case "flow":
		return c.cmdFlow(rest)
	case "stress":
		return c.cmdStress(rest)
	case "db-prompt":
		return c.cmdDBPrompt(rest)
	case "sync":
		return c.cmdSync(rest)
	case "server":
		return c.cmdServer(rest)
	case "history":
		return c.cmdHistory(rest)
	case "export":
		return c.cmdExport(rest)
	case "import":
		return c.cmdImport(rest)
	case "import-postman":
		return c.cmdImportPostman(rest)
	default:
		return c.writeError(fmt.Errorf("unknown subcommand %q (run 'lpost --help')", cmd))
	}
}

// printHelp outputs the attributed LPost CLI banner and Phase 1/2 command usage.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (c *CLIController) printHelp() int {
	fmt.Fprintf(c.out, "LPOST // CLI (%s)\n", models.AppVersion)
	fmt.Fprintf(c.out, "Author & Sole Owner: %s\n\n", models.AppOwner)
	fmt.Fprintln(c.out, "Usage:")
	fmt.Fprintln(c.out, "  lpost                                         Launch desktop GUI")
	fmt.Fprintln(c.out, "  lpost --version                               Print version and ownership JSON")
	fmt.Fprintln(c.out, "  lpost init --username U --password P [--base-url URL] [--port 8787] [--lang auto|en|es]")
	fmt.Fprintln(c.out, "  lpost config status                           Show redacted AES config status")
	fmt.Fprintln(c.out, "  lpost locale [--set auto|en|es]               Inspect or override OS locale")
	fmt.Fprintln(c.out, "  lpost projects list|create|get|rename|close|delete ...")
	fmt.Fprintln(c.out, "  lpost env upsert|rename|select|delete ...")
	fmt.Fprintln(c.out, "  lpost api list|create|get|rename|duplicate|delete ...")
	fmt.Fprintln(c.out, "  lpost run --project ID --api ID [--env ENV | --base-url URL]")
	fmt.Fprintln(c.out, "  lpost flow --project ID --flow ID [--env ENV | --base-url URL] [--var k=v ...] [--vars-file f.json|csv]")
	fmt.Fprintln(c.out, "  lpost flow list|create|get|delete|export|import ...")
	fmt.Fprintln(c.out, "  lpost stress --project ID [--api ID | --flow ID] [--base-url URL] --concurrency N [--duration S | --iterations N] [--strategy round_robin|random|unique] [--vars-file f.json|csv]")
	fmt.Fprintln(c.out, "  lpost stress list|create|get|delete|export ...")
	fmt.Fprintln(c.out, "  lpost db-prompt --project ID --dialect sqlite|postgres|sqlserver|mysql [--format sql|json_csv|steps] [--input-file f]")
	fmt.Fprintln(c.out, "  lpost history list --project ID [--api ID] [--limit 20]")
	fmt.Fprintln(c.out, "  lpost history export --id RUN_ID [--out file.json]")
	fmt.Fprintln(c.out, "  lpost export --project ID [--api ID] [--scrub-secrets] [--out file.json]")
	fmt.Fprintln(c.out, "  lpost import --file file.json [--project ID] [--mode upsert|copy]")
	fmt.Fprintln(c.out, "  lpost import-postman --file collection.json [--project ID]")
	return 0
}

// cmdInit initializes the local AES-256 encrypted configuration file and default workspace.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (c *CLIController) cmdInit(args []string) int {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	fs.SetOutput(c.errOut)
	username := fs.String("username", "", "Initial local username")
	password := fs.String("password", "", "Initial local password")
	baseURL := fs.String("base-url", "http://localhost:8080", "Initial API Base URL")
	port := fs.Int("port", 8787, "Local JWT Server API port")
	lang := fs.String("lang", "auto", "UI language preference (auto|en|es)")
	if err := fs.Parse(args); err != nil {
		return c.writeError(err)
	}

	status, err := c.configService.Initialize(models.BootstrapInput{
		Username:       *username,
		Password:       *password,
		DefaultBaseURL: *baseURL,
		ServerPort:     *port,
		Language:       *lang,
	})
	if err != nil {
		return c.writeError(err)
	}
	if _, err := c.localeService.SetLanguagePreference(*lang); err != nil {
		return c.writeError(err)
	}
	if err := c.projectService.EnsureDefaultWorkspace(status.DefaultBaseURL); err != nil {
		return c.writeError(err)
	}
	return c.writeJSON(map[string]any{
		"ok":     true,
		"owner":  models.AppOwner,
		"status": status,
	})
}

// cmdConfig reports redacted local AES-encrypted configuration metadata.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (c *CLIController) cmdConfig(args []string) int {
	sub := "status"
	if len(args) > 0 {
		sub = strings.ToLower(args[0])
	}
	if sub != "status" {
		return c.writeError(fmt.Errorf("unknown config action %q", sub))
	}
	return c.writeJSON(c.configService.GetStatus())
}

// cmdLocale inspects detected OS locale or updates the persisted language preference.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (c *CLIController) cmdLocale(args []string) int {
	fs := flag.NewFlagSet("locale", flag.ContinueOnError)
	fs.SetOutput(c.errOut)
	setLang := fs.String("set", "", "Set language preference (auto|en|es)")
	if err := fs.Parse(args); err != nil {
		return c.writeError(err)
	}
	if *setLang != "" {
		info, err := c.localeService.SetLanguagePreference(*setLang)
		if err != nil {
			return c.writeError(err)
		}
		return c.writeJSON(info)
	}
	return c.writeJSON(c.localeService.GetLocaleInfo())
}

// cmdProjects handles project list, create, get, rename, close, and delete CLI operations.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (c *CLIController) cmdProjects(args []string) int {
	if len(args) == 0 {
		return c.writeError(errors.New("projects requires subcommand: list|create|get|rename|close|delete"))
	}
	sub := strings.ToLower(args[0])
	rest := args[1:]

	switch sub {
	case "list":
		fs := flag.NewFlagSet("projects list", flag.ContinueOnError)
		fs.SetOutput(c.errOut)
		all := fs.Bool("all", false, "Include closed project tabs")
		if err := fs.Parse(rest); err != nil {
			return c.writeError(err)
		}
		var (
			tabs []models.ProjectTabSummary
			err  error
		)
		if *all {
			tabs, err = c.projectService.ListAllProjects()
		} else {
			tabs, err = c.projectService.ListOpenTabs()
		}
		if err != nil {
			return c.writeError(err)
		}
		return c.writeJSON(map[string]any{"projects": tabs})

	case "create":
		fs := flag.NewFlagSet("projects create", flag.ContinueOnError)
		fs.SetOutput(c.errOut)
		name := fs.String("name", "", "Project display name")
		desc := fs.String("desc", "", "Project description")
		baseURL := fs.String("base-url", "", "Optional starter Base URL")
		if err := fs.Parse(rest); err != nil {
			return c.writeError(err)
		}
		proj, err := c.projectService.CreateProject(*name, *desc, *baseURL)
		if err != nil {
			return c.writeError(err)
		}
		return c.writeJSON(proj)

	case "get":
		fs := flag.NewFlagSet("projects get", flag.ContinueOnError)
		fs.SetOutput(c.errOut)
		id := fs.String("id", "", "Project name-ID")
		if err := fs.Parse(rest); err != nil {
			return c.writeError(err)
		}
		proj, err := c.projectService.LoadProject(*id)
		if err != nil {
			return c.writeError(err)
		}
		return c.writeJSON(proj)

	case "rename":
		fs := flag.NewFlagSet("projects rename", flag.ContinueOnError)
		fs.SetOutput(c.errOut)
		id := fs.String("id", "", "Current project name-ID")
		name := fs.String("name", "", "New project name")
		if err := fs.Parse(rest); err != nil {
			return c.writeError(err)
		}
		proj, err := c.projectService.RenameProject(*id, *name)
		if err != nil {
			return c.writeError(err)
		}
		return c.writeJSON(proj)

	case "close":
		fs := flag.NewFlagSet("projects close", flag.ContinueOnError)
		fs.SetOutput(c.errOut)
		id := fs.String("id", "", "Project name-ID")
		if err := fs.Parse(rest); err != nil {
			return c.writeError(err)
		}
		if err := c.projectService.CloseProjectTab(*id); err != nil {
			return c.writeError(err)
		}
		return c.writeJSON(map[string]any{"ok": true, "closed": *id})

	case "delete":
		fs := flag.NewFlagSet("projects delete", flag.ContinueOnError)
		fs.SetOutput(c.errOut)
		id := fs.String("id", "", "Project name-ID")
		if err := fs.Parse(rest); err != nil {
			return c.writeError(err)
		}
		if err := c.projectService.DeleteProject(*id); err != nil {
			return c.writeError(err)
		}
		return c.writeJSON(map[string]any{"ok": true, "deleted": *id})

	default:
		return c.writeError(fmt.Errorf("unknown projects subcommand %q", sub))
	}
}

// cmdEnv handles base URL environment upsert, rename, select, and delete operations.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (c *CLIController) cmdEnv(args []string) int {
	if len(args) == 0 {
		return c.writeError(errors.New("env requires subcommand: upsert|rename|select|delete"))
	}
	sub := strings.ToLower(args[0])
	rest := args[1:]

	switch sub {
	case "upsert":
		fs := flag.NewFlagSet("env upsert", flag.ContinueOnError)
		fs.SetOutput(c.errOut)
		projectID := fs.String("project", "", "Project name-ID")
		name := fs.String("name", "", "Environment display name")
		baseURL := fs.String("base-url", "", "Environment Base URL")
		activate := fs.Bool("activate", false, "Set as active environment")
		if err := fs.Parse(rest); err != nil {
			return c.writeError(err)
		}
		proj, err := c.projectService.UpsertEnvironment(*projectID, *name, *baseURL, *activate)
		if err != nil {
			return c.writeError(err)
		}
		return c.writeJSON(proj)

	case "rename":
		fs := flag.NewFlagSet("env rename", flag.ContinueOnError)
		fs.SetOutput(c.errOut)
		projectID := fs.String("project", "", "Project name-ID")
		envID := fs.String("env", "", "Existing environment name-ID")
		name := fs.String("name", "", "New environment name")
		baseURL := fs.String("base-url", "", "Updated Base URL")
		if err := fs.Parse(rest); err != nil {
			return c.writeError(err)
		}
		proj, err := c.projectService.RenameEnvironment(*projectID, *envID, *name, *baseURL)
		if err != nil {
			return c.writeError(err)
		}
		return c.writeJSON(proj)

	case "select":
		fs := flag.NewFlagSet("env select", flag.ContinueOnError)
		fs.SetOutput(c.errOut)
		projectID := fs.String("project", "", "Project name-ID")
		envID := fs.String("env", "", "Environment name-ID")
		customURL := fs.String("base-url", "", "Inline custom Base URL override")
		if err := fs.Parse(rest); err != nil {
			return c.writeError(err)
		}
		proj, err := c.projectService.SelectActiveBaseURL(*projectID, *envID, *customURL)
		if err != nil {
			return c.writeError(err)
		}
		return c.writeJSON(map[string]any{
			"project":          proj,
			"effectiveBaseUrl": c.projectService.ResolveEffectiveBaseURL(proj),
		})

	case "delete":
		fs := flag.NewFlagSet("env delete", flag.ContinueOnError)
		fs.SetOutput(c.errOut)
		projectID := fs.String("project", "", "Project name-ID")
		envID := fs.String("env", "", "Environment name-ID")
		if err := fs.Parse(rest); err != nil {
			return c.writeError(err)
		}
		proj, err := c.projectService.DeleteEnvironment(*projectID, *envID)
		if err != nil {
			return c.writeError(err)
		}
		return c.writeJSON(proj)

	default:
		return c.writeError(fmt.Errorf("unknown env subcommand %q", sub))
	}
}

// cmdAPI manages project-scoped API definitions via CLI.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (c *CLIController) cmdAPI(args []string) int {
	if len(args) == 0 {
		return c.writeError(errors.New("api requires subcommand: list|create|get|rename|duplicate|delete"))
	}
	sub := strings.ToLower(args[0])
	rest := args[1:]

	switch sub {
	case "list":
		fs := flag.NewFlagSet("api list", flag.ContinueOnError)
		fs.SetOutput(c.errOut)
		projectID := fs.String("project", "", "Project name-ID")
		if err := fs.Parse(rest); err != nil {
			return c.writeError(err)
		}
		list, err := c.apiService.ListAPIs(*projectID)
		if err != nil {
			return c.writeError(err)
		}
		return c.writeJSON(map[string]any{"apis": list})

	case "create":
		fs := flag.NewFlagSet("api create", flag.ContinueOnError)
		fs.SetOutput(c.errOut)
		projectID := fs.String("project", "", "Project name-ID")
		name := fs.String("name", "", "API display name")
		folder := fs.String("folder", "", "Optional folder/group")
		method := fs.String("method", "GET", "HTTP method")
		path := fs.String("path", "/", "Relative path or URL template")
		if err := fs.Parse(rest); err != nil {
			return c.writeError(err)
		}
		api, err := c.apiService.CreateAPI(*projectID, *name, *folder, *method, *path)
		if err != nil {
			return c.writeError(err)
		}
		return c.writeJSON(api)

	case "get":
		fs := flag.NewFlagSet("api get", flag.ContinueOnError)
		fs.SetOutput(c.errOut)
		projectID := fs.String("project", "", "Project name-ID")
		apiID := fs.String("api", "", "API name-ID")
		if err := fs.Parse(rest); err != nil {
			return c.writeError(err)
		}
		api, err := c.apiService.GetAPI(*projectID, *apiID)
		if err != nil {
			return c.writeError(err)
		}
		return c.writeJSON(api)

	case "rename":
		fs := flag.NewFlagSet("api rename", flag.ContinueOnError)
		fs.SetOutput(c.errOut)
		projectID := fs.String("project", "", "Project name-ID")
		apiID := fs.String("api", "", "Current API name-ID")
		name := fs.String("name", "", "New API name")
		if err := fs.Parse(rest); err != nil {
			return c.writeError(err)
		}
		api, err := c.apiService.RenameAPI(*projectID, *apiID, *name)
		if err != nil {
			return c.writeError(err)
		}
		return c.writeJSON(api)

	case "duplicate":
		fs := flag.NewFlagSet("api duplicate", flag.ContinueOnError)
		fs.SetOutput(c.errOut)
		projectID := fs.String("project", "", "Project name-ID")
		apiID := fs.String("api", "", "API name-ID")
		if err := fs.Parse(rest); err != nil {
			return c.writeError(err)
		}
		api, err := c.apiService.DuplicateAPI(*projectID, *apiID)
		if err != nil {
			return c.writeError(err)
		}
		return c.writeJSON(api)

	case "delete":
		fs := flag.NewFlagSet("api delete", flag.ContinueOnError)
		fs.SetOutput(c.errOut)
		projectID := fs.String("project", "", "Project name-ID")
		apiID := fs.String("api", "", "API name-ID")
		if err := fs.Parse(rest); err != nil {
			return c.writeError(err)
		}
		if err := c.apiService.DeleteAPI(*projectID, *apiID); err != nil {
			return c.writeError(err)
		}
		return c.writeJSON(map[string]any{"ok": true, "deleted": *apiID})

	default:
		return c.writeError(fmt.Errorf("unknown api subcommand %q", sub))
	}
}

// cmdRun executes an API request headless against an environment or Base URL override and prints JSON results.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (c *CLIController) cmdRun(args []string) int {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	fs.SetOutput(c.errOut)
	projectID := fs.String("project", "", "Project name-ID")
	apiID := fs.String("api", "", "API name-ID")
	envName := fs.String("env", "", "Optional environment name-ID override")
	baseURL := fs.String("base-url", "", "Optional explicit Base URL override")
	if err := fs.Parse(args); err != nil {
		return c.writeError(err)
	}

	rec, err := c.apiService.ExecuteAPI(*projectID, *apiID, *envName, *baseURL)
	if err != nil {
		return c.writeError(err)
	}
	return c.writeJSON(rec)
}

// cmdHistory lists or exports execution history snapshots via CLI.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (c *CLIController) cmdHistory(args []string) int {
	if len(args) == 0 {
		return c.writeError(errors.New("history requires subcommand: list|export"))
	}
	sub := strings.ToLower(args[0])
	rest := args[1:]

	switch sub {
	case "list":
		fs := flag.NewFlagSet("history list", flag.ContinueOnError)
		fs.SetOutput(c.errOut)
		projectID := fs.String("project", "", "Project name-ID")
		apiID := fs.String("api", "", "Optional API name-ID filter")
		limit := fs.Int("limit", 25, "Max records to return")
		if err := fs.Parse(rest); err != nil {
			return c.writeError(err)
		}
		recs, err := c.apiService.ListHistory(*projectID, *apiID, *limit)
		if err != nil {
			return c.writeError(err)
		}
		return c.writeJSON(map[string]any{"history": recs})

	case "export":
		fs := flag.NewFlagSet("history export", flag.ContinueOnError)
		fs.SetOutput(c.errOut)
		recordID := fs.String("id", "", "History execution record ID")
		outFile := fs.String("out", "", "Optional output file path")
		if err := fs.Parse(rest); err != nil {
			return c.writeError(err)
		}
		payload, err := c.apiService.ExportRunJSON(*recordID)
		if err != nil {
			return c.writeError(err)
		}
		if *outFile != "" {
			if err := os.WriteFile(*outFile, []byte(payload), 0o644); err != nil {
				return c.writeError(err)
			}
			return c.writeJSON(map[string]any{"ok": true, "id": *recordID, "output": *outFile})
		}
		_, _ = fmt.Fprintln(c.out, payload)
		return 0

	default:
		return c.writeError(fmt.Errorf("unknown history subcommand %q", sub))
	}
}

// cmdExport exports a project (lpost.project) or single API (lpost.api) as portable v1 JSON.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (c *CLIController) cmdExport(args []string) int {
	fs := flag.NewFlagSet("export", flag.ContinueOnError)
	fs.SetOutput(c.errOut)
	projectID := fs.String("project", "", "Project name-ID")
	apiID := fs.String("api", "", "Optional API name-ID (exports lpost.api when set)")
	scrub := fs.Bool("scrub-secrets", false, "Redact auth secrets in exported lpost.api")
	outFile := fs.String("out", "", "Optional output file path")
	if err := fs.Parse(args); err != nil {
		return c.writeError(err)
	}

	var (
		payload string
		err     error
	)
	if strings.TrimSpace(*apiID) != "" {
		payload, err = c.apiService.ExportAPIJSON(*projectID, *apiID, *scrub)
	} else {
		payload, err = c.projectService.ExportProjectJSON(*projectID)
	}
	if err != nil {
		return c.writeError(err)
	}

	if *outFile != "" {
		if err := os.WriteFile(*outFile, []byte(payload), 0o644); err != nil {
			return c.writeError(fmt.Errorf("write export file: %w", err))
		}
		return c.writeJSON(map[string]any{
			"ok":        true,
			"projectId": models.SlugifyName(*projectID),
			"apiId":     models.SlugifyName(*apiID),
			"output":    *outFile,
		})
	}

	_, _ = fmt.Fprintln(c.out, payload)
	return 0
}

// cmdImport imports an lpost.project or lpost.api v1 JSON file with upsert (default) or copy semantics.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (c *CLIController) cmdImport(args []string) int {
	fs := flag.NewFlagSet("import", flag.ContinueOnError)
	fs.SetOutput(c.errOut)
	filePath := fs.String("file", "", "Path to lpost.project or lpost.api JSON file")
	projectID := fs.String("project", "", "Target project name-ID (required for lpost.api)")
	mode := fs.String("mode", string(models.ImportModeUpsert), "Import mode: upsert or copy")
	if err := fs.Parse(args); err != nil {
		return c.writeError(err)
	}

	if strings.TrimSpace(*filePath) == "" {
		return c.writeError(errors.New("--file is required"))
	}
	raw, err := os.ReadFile(*filePath)
	if err != nil {
		return c.writeError(fmt.Errorf("read import file: %w", err))
	}

	var probe struct {
		Kind string `json:"kind"`
	}
	_ = json.Unmarshal(raw, &probe)

	if probe.Kind == models.KindAPI {
		res, err := c.apiService.ImportAPIJSON(*projectID, string(raw), models.ImportMode(*mode))
		if err != nil {
			return c.writeError(err)
		}
		return c.writeJSON(res)
	}
	if probe.Kind == models.KindFlow {
		res, err := c.flowService.ImportFlowJSON(*projectID, string(raw), models.ImportMode(*mode))
		if err != nil {
			return c.writeError(err)
		}
		return c.writeJSON(res)
	}
	if probe.Kind == models.KindStress {
		res, err := c.stressService.ImportStressJSON(*projectID, string(raw), models.ImportMode(*mode))
		if err != nil {
			return c.writeError(err)
		}
		return c.writeJSON(res)
	}

	result, err := c.projectService.ImportProjectJSON(string(raw), models.ImportMode(*mode))
	if err != nil {
		return c.writeError(err)
	}
	return c.writeJSON(result)
}

// repeatStringFlag captures repeatable CLI flags such as --var key=value.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type repeatStringFlag []string

// String renders repeatable flag values for flag.Value interface compliance.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *repeatStringFlag) String() string { return strings.Join(*r, ",") }

// Set appends one flag occurrence.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (r *repeatStringFlag) Set(v string) error {
	*r = append(*r, v)
	return nil
}

// cmdFlow handles visual workflow CRUD, parameterized runs (--var key=value), batch runs (--vars-file), and lpost.flow export/import.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (c *CLIController) cmdFlow(args []string) int {
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		sub := strings.ToLower(args[0])
		rest := args[1:]
		switch sub {
		case "run":
			return c.cmdFlowRun(rest)
		case "list":
			fs := flag.NewFlagSet("flow list", flag.ContinueOnError)
			fs.SetOutput(c.errOut)
			projectID := fs.String("project", "", "Project name-ID")
			if err := fs.Parse(rest); err != nil {
				return c.writeError(err)
			}
			list, err := c.flowService.ListFlows(*projectID)
			if err != nil {
				return c.writeError(err)
			}
			return c.writeJSON(map[string]any{"flows": list})
		case "create":
			fs := flag.NewFlagSet("flow create", flag.ContinueOnError)
			fs.SetOutput(c.errOut)
			projectID := fs.String("project", "", "Project name-ID")
			name := fs.String("name", "", "Workflow name")
			desc := fs.String("desc", "", "Workflow description")
			if err := fs.Parse(rest); err != nil {
				return c.writeError(err)
			}
			flow, err := c.flowService.CreateFlow(*projectID, *name, *desc)
			if err != nil {
				return c.writeError(err)
			}
			return c.writeJSON(flow)
		case "get":
			fs := flag.NewFlagSet("flow get", flag.ContinueOnError)
			fs.SetOutput(c.errOut)
			projectID := fs.String("project", "", "Project name-ID")
			flowID := fs.String("flow", "", "Workflow name-ID")
			if err := fs.Parse(rest); err != nil {
				return c.writeError(err)
			}
			flow, err := c.flowService.GetFlow(*projectID, *flowID)
			if err != nil {
				return c.writeError(err)
			}
			return c.writeJSON(flow)
		case "delete":
			fs := flag.NewFlagSet("flow delete", flag.ContinueOnError)
			fs.SetOutput(c.errOut)
			projectID := fs.String("project", "", "Project name-ID")
			flowID := fs.String("flow", "", "Workflow name-ID")
			if err := fs.Parse(rest); err != nil {
				return c.writeError(err)
			}
			if err := c.flowService.DeleteFlow(*projectID, *flowID); err != nil {
				return c.writeError(err)
			}
			return c.writeJSON(map[string]any{"ok": true, "deleted": *flowID})
		case "export":
			fs := flag.NewFlagSet("flow export", flag.ContinueOnError)
			fs.SetOutput(c.errOut)
			projectID := fs.String("project", "", "Project name-ID")
			flowID := fs.String("flow", "", "Workflow name-ID")
			bundleAPIs := fs.Bool("bundle-apis", true, "Embed referenced API definitions")
			outFile := fs.String("out", "", "Optional output file")
			if err := fs.Parse(rest); err != nil {
				return c.writeError(err)
			}
			payload, err := c.flowService.ExportFlowJSON(*projectID, *flowID, *bundleAPIs)
			if err != nil {
				return c.writeError(err)
			}
			if *outFile != "" {
				if err := os.WriteFile(*outFile, []byte(payload), 0o644); err != nil {
					return c.writeError(err)
				}
				return c.writeJSON(map[string]any{"ok": true, "flowId": models.SlugifyName(*flowID), "output": *outFile})
			}
			_, _ = fmt.Fprintln(c.out, payload)
			return 0
		}
	}
	return c.cmdFlowRun(args)
}

// cmdFlowRun executes a visual workflow with repeatable --var overrides or --vars-file batch dataset.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (c *CLIController) cmdFlowRun(args []string) int {
	fs := flag.NewFlagSet("flow", flag.ContinueOnError)
	fs.SetOutput(c.errOut)
	projectID := fs.String("project", "", "Project name-ID")
	flowID := fs.String("flow", "", "Workflow name-ID")
	envName := fs.String("env", "", "Optional environment override")
	baseURL := fs.String("base-url", "", "Optional Base URL override")
	varsFile := fs.String("vars-file", "", "Optional JSON or CSV batch variables file")
	var varFlags repeatStringFlag
	fs.Var(&varFlags, "var", "Repeatable variable override key=value")
	if err := fs.Parse(args); err != nil {
		return c.writeError(err)
	}

	if strings.TrimSpace(*varsFile) != "" {
		raw, err := os.ReadFile(*varsFile)
		if err != nil {
			return c.writeError(err)
		}
		scenarios, err := services.ParseBatchScenarios(string(raw))
		if err != nil {
			return c.writeError(err)
		}
		res, err := c.flowService.ExecuteBatch(*projectID, *flowID, *envName, *baseURL, scenarios)
		if err != nil {
			return c.writeError(err)
		}
		return c.writeJSON(res)
	}

	overrides := make(map[string]string, len(varFlags))
	for _, entry := range varFlags {
		if idx := strings.Index(entry, "="); idx > 0 {
			overrides[strings.TrimSpace(entry[:idx])] = entry[idx+1:]
		}
	}
	res, err := c.flowService.ExecuteFlow(*projectID, *flowID, *envName, *baseURL, overrides)
	if err != nil {
		return c.writeError(err)
	}
	return c.writeJSON(res)
}

// cmdStress manages stress profiles and runs headless concurrent load tests outputting structured JSON metrics.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (c *CLIController) cmdStress(args []string) int {
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		sub := strings.ToLower(args[0])
		rest := args[1:]
		switch sub {
		case "list":
			fs := flag.NewFlagSet("stress list", flag.ContinueOnError)
			fs.SetOutput(c.errOut)
			projectID := fs.String("project", "", "Project name-ID")
			if err := fs.Parse(rest); err != nil {
				return c.writeError(err)
			}
			list, err := c.stressService.ListProfiles(*projectID)
			if err != nil {
				return c.writeError(err)
			}
			return c.writeJSON(map[string]any{"stressProfiles": list})
		case "create":
			fs := flag.NewFlagSet("stress create", flag.ContinueOnError)
			fs.SetOutput(c.errOut)
			projectID := fs.String("project", "", "Project name-ID")
			name := fs.String("name", "", "Stress profile name")
			targetType := fs.String("target-type", "api", "api or flow")
			targetID := fs.String("target", "", "API or Flow name-ID")
			if err := fs.Parse(rest); err != nil {
				return c.writeError(err)
			}
			prof, err := c.stressService.CreateProfile(*projectID, *name, *targetType, *targetID)
			if err != nil {
				return c.writeError(err)
			}
			return c.writeJSON(prof)
		case "get":
			fs := flag.NewFlagSet("stress get", flag.ContinueOnError)
			fs.SetOutput(c.errOut)
			projectID := fs.String("project", "", "Project name-ID")
			profileID := fs.String("profile", "", "Stress profile name-ID")
			if err := fs.Parse(rest); err != nil {
				return c.writeError(err)
			}
			prof, err := c.stressService.GetProfile(*projectID, *profileID)
			if err != nil {
				return c.writeError(err)
			}
			return c.writeJSON(prof)
		case "delete":
			fs := flag.NewFlagSet("stress delete", flag.ContinueOnError)
			fs.SetOutput(c.errOut)
			projectID := fs.String("project", "", "Project name-ID")
			profileID := fs.String("profile", "", "Stress profile name-ID")
			if err := fs.Parse(rest); err != nil {
				return c.writeError(err)
			}
			if err := c.stressService.DeleteProfile(*projectID, *profileID); err != nil {
				return c.writeError(err)
			}
			return c.writeJSON(map[string]any{"ok": true, "deleted": *profileID})
		case "export":
			fs := flag.NewFlagSet("stress export", flag.ContinueOnError)
			fs.SetOutput(c.errOut)
			projectID := fs.String("project", "", "Project name-ID")
			profileID := fs.String("profile", "", "Stress profile name-ID")
			outFile := fs.String("out", "", "Optional output file path")
			if err := fs.Parse(rest); err != nil {
				return c.writeError(err)
			}
			payload, err := c.stressService.ExportStressJSON(*projectID, *profileID)
			if err != nil {
				return c.writeError(err)
			}
			if *outFile != "" {
				if err := os.WriteFile(*outFile, []byte(payload), 0o644); err != nil {
					return c.writeError(err)
				}
				return c.writeJSON(map[string]any{"ok": true, "profileId": models.SlugifyName(*profileID), "output": *outFile})
			}
			_, _ = fmt.Fprintln(c.out, payload)
			return 0
		}
	}

	fs := flag.NewFlagSet("stress", flag.ContinueOnError)
	fs.SetOutput(c.errOut)
	projectID := fs.String("project", "", "Project name-ID")
	profileID := fs.String("profile", "", "Optional saved stress profile name-ID")
	apiID := fs.String("api", "", "Target API name-ID")
	flowID := fs.String("flow", "", "Target QA Flow name-ID")
	envName := fs.String("env", "", "Optional environment override")
	baseURL := fs.String("base-url", "", "Optional Base URL override")
	concurrency := fs.Int("concurrency", 5, "Concurrent virtual users")
	iterations := fs.Int("iterations", 0, "Total iterations (default when duration unset)")
	durationSec := fs.Int("duration", 0, "Test duration in seconds")
	strategy := fs.String("strategy", "round_robin", "Device allocation strategy: round_robin|random|unique")
	varsFile := fs.String("vars-file", "", "Optional JSON/CSV device variables pool file")
	if err := fs.Parse(args); err != nil {
		return c.writeError(err)
	}

	var prof models.StressProfile
	if strings.TrimSpace(*profileID) != "" {
		loaded, err := c.stressService.GetProfile(*projectID, *profileID)
		if err != nil {
			return c.writeError(err)
		}
		prof = *loaded
	} else {
		prof = models.StressProfile{
			ProjectID:          *projectID,
			Concurrency:        *concurrency,
			AllocationStrategy: *strategy,
			Mode:               "iterations",
			TotalIterations:    20,
		}
	}

	if strings.TrimSpace(*flowID) != "" {
		prof.TargetType = "flow"
		prof.TargetID = *flowID
	} else if strings.TrimSpace(*apiID) != "" {
		prof.TargetType = "api"
		prof.TargetID = *apiID
	}
	if strings.TrimSpace(*envName) != "" {
		prof.EnvOverride = *envName
	}
	if strings.TrimSpace(*baseURL) != "" {
		prof.BaseURLOverride = *baseURL
	}
	if *durationSec > 0 {
		prof.Mode = "duration"
		prof.DurationSeconds = *durationSec
	} else if *iterations > 0 {
		prof.Mode = "iterations"
		prof.TotalIterations = *iterations
	}
	if strings.TrimSpace(*varsFile) != "" {
		raw, err := os.ReadFile(*varsFile)
		if err != nil {
			return c.writeError(err)
		}
		pool, err := services.ParseDevicePool(string(raw))
		if err != nil {
			return c.writeError(err)
		}
		prof.DevicePool = pool
	}

	res, err := c.stressService.ExecuteStress(context.Background(), prof, nil)
	if err != nil {
		return c.writeError(err)
	}
	return c.writeJSON(res)
}

// cmdDBPrompt generates an AI-ready database schema & seed prompt from project APIs and/or raw input file.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (c *CLIController) cmdDBPrompt(args []string) int {
	fs := flag.NewFlagSet("db-prompt", flag.ContinueOnError)
	fs.SetOutput(c.errOut)
	projectID := fs.String("project", "", "Project name-ID")
	dialect := fs.String("dialect", "sqlite", "Target SQL dialect: sqlite|postgres|sqlserver|mysql")
	seedFormat := fs.String("format", "sql", "Seed output format: sql|json_csv|steps")
	inputFile := fs.String("input-file", "", "Optional raw API/Postman/notes file path")
	outFile := fs.String("out", "", "Optional markdown output file path")
	if err := fs.Parse(args); err != nil {
		return c.writeError(err)
	}

	rawInput := ""
	if strings.TrimSpace(*inputFile) != "" {
		data, err := os.ReadFile(*inputFile)
		if err != nil {
			return c.writeError(err)
		}
		rawInput = string(data)
	}

	res, err := c.dbPromptService.GeneratePrompt(models.DBPromptRequest{
		ProjectID:  *projectID,
		RawInput:   rawInput,
		Dialect:    *dialect,
		SeedFormat: *seedFormat,
	})
	if err != nil {
		return c.writeError(err)
	}
	if *outFile != "" {
		if err := os.WriteFile(*outFile, []byte(res.Prompt), 0o644); err != nil {
			return c.writeError(err)
		}
		return c.writeJSON(map[string]any{"ok": true, "dialect": res.Dialect, "output": *outFile})
	}
	return c.writeJSON(res)
}

// cmdImportPostman imports a Postman Collection v2.1 JSON file into LPost name-keyed APIs.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (c *CLIController) cmdImportPostman(args []string) int {
	fs := flag.NewFlagSet("import-postman", flag.ContinueOnError)
	fs.SetOutput(c.errOut)
	filePath := fs.String("file", "", "Path to Postman Collection v2.1 JSON")
	projectID := fs.String("project", "", "Optional target project name-ID (defaults to collection name)")
	if err := fs.Parse(args); err != nil {
		return c.writeError(err)
	}
	if strings.TrimSpace(*filePath) == "" {
		return c.writeError(errors.New("--file is required"))
	}
	raw, err := os.ReadFile(*filePath)
	if err != nil {
		return c.writeError(err)
	}
	res, err := c.apiService.ImportPostmanCollection(*projectID, string(raw))
	if err != nil {
		return c.writeError(err)
	}
	return c.writeJSON(res)
}

// cmdSync manages Cloud Drive backup configuration, OAuth login, folder selection, and workspace synchronization.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (c *CLIController) cmdSync(args []string) int {
	if len(args) == 0 {
		return c.writeJSON(c.cloudSyncService.GetStatus())
	}
	sub := strings.ToLower(strings.TrimSpace(args[0]))
	rest := args[1:]

	switch sub {
	case "status":
		return c.writeJSON(c.cloudSyncService.GetStatus())

	case "detect":
		return c.writeJSON(map[string]any{"detected": c.cloudSyncService.DetectDesktopCloudFolders()})

	case "local-folder":
		fs := flag.NewFlagSet("sync local-folder", flag.ContinueOnError)
		fs.SetOutput(c.errOut)
		dirPath := fs.String("path", "", "Desktop cloud folder path (e.g. G:\\Mi unidad\\lpost)")
		autoSync := fs.Bool("auto-sync", true, "Enable background auto-sync")
		scrub := fs.Bool("scrub-secrets", false, "Redact auth secrets before writing backup JSON")
		if err := fs.Parse(rest); err != nil {
			return c.writeError(err)
		}
		st, err := c.cloudSyncService.SelectLocalFolder(*dirPath, *autoSync, *scrub)
		if err != nil {
			return c.writeError(err)
		}
		return c.writeJSON(st)

	case "config":
		fs := flag.NewFlagSet("sync config", flag.ContinueOnError)
		fs.SetOutput(c.errOut)
		provider := fs.String("provider", models.ProviderGoogleDrive, "Cloud Drive provider (google-drive)")
		clientID := fs.String("client-id", "", "OAuth Client ID")
		clientSecret := fs.String("client-secret", "", "Optional OAuth Client Secret")
		autoSync := fs.Bool("auto-sync", true, "Enable background auto-sync")
		scrub := fs.Bool("scrub-secrets", false, "Redact auth secrets before uploading to Drive")
		if err := fs.Parse(rest); err != nil {
			return c.writeError(err)
		}
		st, err := c.cloudSyncService.SaveConfig(models.CloudDriveConfigInput{
			Provider:     *provider,
			ClientID:     *clientID,
			ClientSecret: *clientSecret,
			AutoSync:     *autoSync,
			ScrubSecrets: *scrub,
		})
		if err != nil {
			return c.writeError(err)
		}
		return c.writeJSON(st)

	case "login":
		st, err := c.cloudSyncService.StartInteractiveLogin(context.Background())
		if err != nil {
			return c.writeError(err)
		}
		return c.writeJSON(st)

	case "disconnect":
		st, err := c.cloudSyncService.Disconnect()
		if err != nil {
			return c.writeError(err)
		}
		return c.writeJSON(st)

	case "folders":
		fs := flag.NewFlagSet("sync folders", flag.ContinueOnError)
		fs.SetOutput(c.errOut)
		parentID := fs.String("parent", "root", "Parent folder ID")
		search := fs.String("search", "", "Optional folder name filter")
		if err := fs.Parse(rest); err != nil {
			return c.writeError(err)
		}
		folders, err := c.cloudSyncService.ListFolders(context.Background(), *parentID, *search)
		if err != nil {
			return c.writeError(err)
		}
		return c.writeJSON(map[string]any{"folders": folders})

	case "create-folder":
		fs := flag.NewFlagSet("sync create-folder", flag.ContinueOnError)
		fs.SetOutput(c.errOut)
		parentID := fs.String("parent", "root", "Parent folder ID")
		name := fs.String("name", "", "New folder name")
		if err := fs.Parse(rest); err != nil {
			return c.writeError(err)
		}
		folder, err := c.cloudSyncService.CreateFolder(context.Background(), *parentID, *name)
		if err != nil {
			return c.writeError(err)
		}
		return c.writeJSON(folder)

	case "select-folder":
		fs := flag.NewFlagSet("sync select-folder", flag.ContinueOnError)
		fs.SetOutput(c.errOut)
		folderID := fs.String("id", "", "Drive folder ID")
		folderName := fs.String("name", "", "Drive folder display name")
		folderPath := fs.String("path", "", "Drive folder breadcrumb path")
		if err := fs.Parse(rest); err != nil {
			return c.writeError(err)
		}
		st, err := c.cloudSyncService.SelectFolder(*folderID, *folderName, *folderPath)
		if err != nil {
			return c.writeError(err)
		}
		return c.writeJSON(st)

	case "now", "sync", "push", "pull":
		dir := sub
		if dir == "now" {
			dir = "sync"
		}
		res, err := c.cloudSyncService.SyncNow(context.Background(), dir)
		if err != nil {
			return c.writeError(err)
		}
		return c.writeJSON(res)

	default:
		return c.writeError(fmt.Errorf("unknown sync subcommand %q", sub))
	}
}

// cmdServer starts the optional Local JWT Server API for headless automation.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (c *CLIController) cmdServer(args []string) int {
	fs := flag.NewFlagSet("server", flag.ContinueOnError)
	fs.SetOutput(c.errOut)
	host := fs.String("host", "127.0.0.1", "Bind host address")
	port := fs.Int("port", 0, "Bind port (defaults to configured port or 8787)")
	if err := fs.Parse(args); err != nil {
		return c.writeError(err)
	}
	srv := NewServerController(
		c.projectService,
		c.apiService,
		c.flowService,
		c.stressService,
		c.cloudSyncService,
		c.configService,
		c.logger,
	)
	if err := srv.ListenAndServe(context.Background(), *host, *port); err != nil {
		return c.writeError(err)
	}
	return 0
}

// writeJSON prints indented JSON to stdout and returns exit code 0.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (c *CLIController) writeJSON(v any) int {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return c.writeError(err)
	}
	_, _ = fmt.Fprintln(c.out, string(raw))
	return 0
}

// writeError emits a structured JSON error payload to stderr and returns exit code 1.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (c *CLIController) writeError(err error) int {
	payload, _ := json.Marshal(map[string]any{
		"ok":    false,
		"error": err.Error(),
	})
	_, _ = fmt.Fprintln(c.errOut, string(payload))
	return 1
}
