package internal

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/aostore-ar/permaclaw/pkg/aomem"
	"github.com/aostore-ar/permaclaw/pkg/config"
)

const Logo = "🦞"

// GetPermaClawHome returns the permaclaw home directory.
// Priority: $PERMACLAW_HOME > ~/.permaclaw
func GetPermaClawHome() string {
	if home := os.Getenv("PERMACLAW_HOME"); home != "" {
		return home
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".permaclaw")
}

func GetConfigPath() string {
	if configPath := os.Getenv("PERMACLAW_CONFIG"); configPath != "" {
		return configPath
	}
	return filepath.Join(GetPermaClawHome(), "config.json")
}

func LoadConfig() (*config.Config, error) {
	return config.LoadConfig(GetConfigPath())
}

// ListBiocomputeProcesses prints all biocompute processes owned by the current wallet.
func ListBiocomputeProcesses(client *aomem.MainProcessClient) error {
	ctx := context.Background()
	procs, err := client.ListProcesses(ctx, "biocompute")
	if err != nil {
		return fmt.Errorf("failed to list biocompute processes: %w", err)
	}
	if len(procs) == 0 {
		fmt.Println("No biocompute processes found.")
		return nil
	}
	fmt.Println("\nBiocompute Processes:")
	for _, p := range procs {
		fmt.Printf("  %s\n", p.ID)
		fmt.Printf("    Name: %s\n", p.Name)
		fmt.Printf("    Created: %s\n", p.CreatedAt.Format("2006-01-02 15:04"))
		fmt.Printf("    Public: %v\n", p.Public)
		if p.TokenGate != nil && p.TokenGate.Enabled {
			fmt.Printf("    Token gate: %.2f %s\n", p.TokenGate.MinAmount, p.TokenGate.TokenID)
		}
	}
	return nil
}

// ListMemoryProcesses prints all memory processes owned by the current wallet.
func ListMemoryProcesses(client *aomem.MainProcessClient) error {
	ctx := context.Background()
	procs, err := client.ListProcesses(ctx, "memory")
	if err != nil {
		return fmt.Errorf("failed to list memory processes: %w", err)
	}
	if len(procs) == 0 {
		fmt.Println("No memory processes found.")
		return nil
	}
	fmt.Println("\nMemory Processes:")
	for _, p := range procs {
		fmt.Printf("  %s\n", p.ID)
		fmt.Printf("    Name: %s\n", p.Name)
		fmt.Printf("    Created: %s\n", p.CreatedAt.Format("2006-01-02 15:04"))
		fmt.Printf("    Public: %v\n", p.Public)
		if p.TokenGate != nil && p.TokenGate.Enabled {
			fmt.Printf("    Token gate: %.2f %s\n", p.TokenGate.MinAmount, p.TokenGate.TokenID)
		}
	}
	return nil
}

// RebuildLocalCache simulates rebuilding the local cache by fetching processes from main registry.
func RebuildLocalCache(client *aomem.MainProcessClient) error {
	ctx := context.Background()
	procs, err := client.ListProcesses(ctx, "memory")
	if err != nil {
		return fmt.Errorf("failed to fetch processes from main registry: %w", err)
	}
	fmt.Printf("Recovered %d memory processes.\n", len(procs))
	return nil
}

// LoadAOWalletAndConfig loads the config and returns the AO wallet signer and main process client.
func LoadAOWalletAndConfig() (*aomem.MainProcessClient, *config.Config, error) {
	cfg, err := LoadConfig()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to load config: %w", err)
	}
	if cfg.WalletPath == "" {
		return nil, nil, fmt.Errorf("wallet_path not set in config")
	}
	if cfg.MainProcessID == "" {
		return nil, nil, fmt.Errorf("main_process_id not set in config")
	}
	s, err := aomem.LoadWallet(cfg.WalletPath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to load wallet: %w", err)
	}
	client := aomem.NewMainProcessClient(cfg.MainProcessID, s, "", "")
	return client, cfg, nil
}

// FormatVersion returns the version string with optional git commit
// Deprecated: Use pkg/config.FormatVersion instead
func FormatVersion() string {
	return config.FormatVersion()
}

// FormatBuildInfo returns build time and go version info
// Deprecated: Use pkg/config.FormatBuildInfo instead
func FormatBuildInfo() (string, string) {
	return config.FormatBuildInfo()
}

// GetVersion returns the version string
// Deprecated: Use pkg/config.GetVersion instead
func GetVersion() string {
	return config.GetVersion()
}