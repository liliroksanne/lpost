// Package main boots LPost either in headless CLI mode or as the Wails desktop GUI application.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package main

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"

	"lpost/internal/controllers"
	"lpost/internal/models"
	"lpost/internal/repositories"
	"lpost/internal/services"
)

//go:embed all:frontend/dist
var assets embed.FS

// main wires SQLite repositories, encryption/locale/project services, and dispatches CLI or Wails GUI.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func main() {
	dataDir := resolveDataDir()
	repoRoot := resolveRepoRoot()

	db, err := repositories.OpenDatabase(filepath.Join(dataDir, "lpost.db"))
	if err != nil {
		fmt.Fprintf(os.Stderr, `{"ok":false,"error":%q}`+"\n", err.Error())
		os.Exit(1)
	}
	defer func() { _ = db.Close() }()

	logger := services.NewLoggerService(dataDir)
	cryptoSvc := services.NewCryptoService(filepath.Join(dataDir, "lpost.key"))
	configSvc := services.NewConfigService(filepath.Join(dataDir, "config.enc"), cryptoSvc, logger)
	projectRepo := repositories.NewProjectRepository(db.DB)
	apiRepo := repositories.NewAPIRepository(db.DB)
	flowRepo := repositories.NewFlowRepository(db.DB)
	stressRepo := repositories.NewStressRepository(db.DB)
	localeSvc := services.NewLocaleService(projectRepo)
	projectSvc := services.NewProjectService(projectRepo, logger)
	projectSvc.AttachAPIRepository(apiRepo)
	projectSvc.AttachFlowRepository(flowRepo)
	projectSvc.AttachStressRepository(stressRepo)
	authSvc := services.NewAuthService()
	apiSvc := services.NewAPIService(apiRepo, projectRepo, projectSvc, authSvc, logger)
	flowSvc := services.NewFlowService(flowRepo, apiRepo, projectRepo, apiSvc, logger)
	stressSvc := services.NewStressService(stressRepo, apiRepo, flowRepo, projectRepo, apiSvc, flowSvc, logger)
	dbPromptSvc := services.NewDBPromptService(apiRepo, projectRepo)
	cloudSyncSvc := services.NewCloudSyncService(configSvc, projectRepo, projectSvc, logger)

	// Any CLI argument (other than --gui) routes to headless CLI parity mode without opening a window.
	if len(os.Args) > 1 && os.Args[1] != "--gui" {
		cli := controllers.NewCLIController(os.Stdout, os.Stderr, projectSvc, apiSvc, flowSvc, stressSvc, dbPromptSvc, cloudSyncSvc, configSvc, localeSvc, logger)
		os.Exit(cli.Execute(os.Args[1:]))
	}

	appController := controllers.NewAppController(dataDir, repoRoot, projectSvc, apiSvc, flowSvc, stressSvc, dbPromptSvc, cloudSyncSvc, configSvc, localeSvc, logger)

	err = wails.Run(&options.App{
		Title:     fmt.Sprintf("%s // WORKSPACE — %s", models.AppName, models.AppOwner),
		Width:     1120,
		Height:    700,
		MinWidth:  420,
		MinHeight: 540,
		Frameless: true,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		// Canonical Light Cyberpunk Console canvas background (#F6F3F6).
		BackgroundColour: &options.RGBA{R: 246, G: 243, B: 246, A: 1},
		Windows: &windows.Options{
			DisableFramelessWindowDecorations: false,
		},
		OnStartup: appController.Startup,
		Bind: []interface{}{
			appController,
		},
	})
	if err != nil {
		logger.WriteFailureSnapshot("app.wails_run", "", "", err, nil)
		fmt.Fprintf(os.Stderr, "LPost launch error: %v\n", err)
		os.Exit(1)
	}
}

// resolveDataDir determines the local storage directory, honoring LPOST_DATA_DIR for isolated tests or portable runs.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func resolveDataDir() string {
	if custom := os.Getenv("LPOST_DATA_DIR"); custom != "" {
		return custom
	}
	if cfgDir, err := os.UserConfigDir(); err == nil && cfgDir != "" {
		return filepath.Join(cfgDir, "LPost")
	}
	return filepath.Join(".", "data")
}

// resolveRepoRoot locates LICENSE relative to the working directory or executable path.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func resolveRepoRoot() string {
	if wd, err := os.Getwd(); err == nil {
		if _, statErr := os.Stat(filepath.Join(wd, "LICENSE")); statErr == nil {
			return wd
		}
	}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		for i := 0; i < 4; i++ {
			if _, statErr := os.Stat(filepath.Join(dir, "LICENSE")); statErr == nil {
				return dir
			}
			dir = filepath.Dir(dir)
		}
	}
	return ""
}
