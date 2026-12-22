package cli

import (
	"github.com/pragmatico/markist-cli/internal/api"
	"github.com/pragmatico/markist-cli/internal/config"
)

// signedInClient loads the saved session and builds an API client from it, or
// returns ErrNotLoggedIn when there is none.
func signedInClient() (*api.Client, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	if cfg.Auth.AccessToken == "" {
		return nil, ErrNotLoggedIn
	}
	return api.NewClientFromConfig(resolveAPIURL(flags.apiURL, cfg.APIURL), cfg), nil
}
