package router

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/framework/primary/model"
)

// TODO : Move this to a separate package, new standard sdk / libs
func (client *router) NewServeMux() *runtime.ServeMux {
	return runtime.NewServeMux(
		runtime.WithRoutingErrorHandler(client.routingErrorHandler),
	)
}

func (client *router) routingErrorHandler(ctx context.Context, sm *runtime.ServeMux, m runtime.Marshaler, w http.ResponseWriter, r *http.Request, httpStatus int) {
	buf, _ := json.Marshal(model.Response{
		Status:  httpStatus,
		Message: http.StatusText(httpStatus),
	})
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(httpStatus)
	_, _ = w.Write(buf)
}
