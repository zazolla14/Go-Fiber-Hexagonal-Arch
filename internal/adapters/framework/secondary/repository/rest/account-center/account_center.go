package accountcenter

import (
	"context"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/ports/secondary/rest"
	sdkgo "gitlab.edot.id/edot/core-api/sdk/sdk-go"
	sdkConfig "gitlab.edot.id/edot/core-api/sdk/sdk-go/config"
)

type accountCenter struct {
	client *sdkgo.Client
	config Config
}

type Config struct {
	Host         string
	ClientId     string
	ClientSecret string
	Env          string
}

func NewAccountCenterRepository(ctx context.Context, config Config) (rest.AccountCenterInterface, error) {
	// Facade Pattern for entity.NewAccountCenterConfig
	accountCenterConfig, err := sdkConfig.NewAccountCenterConfig(config.Host, "/", config.ClientId, config.ClientSecret, "", "openid profile offline_access")
	if err != nil {
		return nil, err
	}
	client := sdkgo.NewClient(ctx, "local", sdkgo.ClientConfig{AccountCenterConfig: accountCenterConfig})
	return &accountCenter{
		client: client,
		config: config,
	}, nil
}
