package biocompute

import (
	"github.com/aostore-ar/permaclaw/cmd/permaclaw/internal"
	"github.com/aostore-ar/permaclaw/pkg/aomem"
	"github.com/aostore-ar/permaclaw/pkg/config"
)

// LoadWalletAndConfig loads the config and returns the main process client.
func LoadWalletAndConfig() (*aomem.MainProcessClient, *config.Config, error) {
	return internal.LoadAOWalletAndConfig()
}
