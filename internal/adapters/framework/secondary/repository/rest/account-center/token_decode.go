package accountcenter

import (
	"context"
	"strconv"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
)

func (client *accountCenter) TokenDecode(ctx context.Context, token string) (response entity.User, err error) {
	ctx, span := otelx.Tracer().Start(ctx, "internal:adapters:framework:secondary:repository:rest:account-center:TokenDecode")
	defer span.End()

	claims, err := client.client.GetAccountCenterService(ctx).TokenDecode(ctx, token, client.config.Env)
	if err != nil {
		return response, err
	}
	response.Id, _ = strconv.ParseInt(claims.Sub, 10, 64)
	response.Name = claims.PreferredUsername
	response.Username = claims.PreferredUsername

	return response, nil
}
