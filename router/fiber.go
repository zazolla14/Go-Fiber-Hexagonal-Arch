package router

import (
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/gofiber/contrib/otelfiber/v2"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	middlewareLogger "github.com/gofiber/fiber/v2/middleware/logger"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/framework/primary/model"
	uerr "gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/util/error"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

func (client *router) RunFiber() error {
	router := fiber.New()
	router.Use(middlewareLogger.New(middlewareLogger.Config{
		Format: "[${time}] ${ip}  ${status} - ${latency} ${method} ${path}\n",
	}))

	router.Use(otelfiber.Middleware())
	router.Use(cors.New())
	router.Use(recoverer)

	router.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(model.Response{
			Status: http.StatusOK,
		})
	})

	products := router.Group("products")

	productsV1 := products.Group("v1")

	productsV1.Post("/", client.middleware.MiddlewareFiber, client.productFiber.CreateProduct)
	productsV1.Put("/:id", client.middleware.MiddlewareFiber, client.productFiber.EditProduct)
	productsV1.Delete("/:id", client.middleware.MiddlewareFiber, client.productFiber.DeleteProduct)
	productsV1.Get("/:id", client.middleware.MiddlewareFiber, client.productFiber.GetProductById)
	productsV1.Get("/", client.middleware.MiddlewareFiber, client.productFiber.GetProductList)
	productsV1.Post("/bulk", client.middleware.MiddlewareFiber, client.productFiber.BulkCreateProduct)

	err := router.Listen(fmt.Sprintf(":%d", client.restFiberPort))
	if err != nil {
		slog.ErrorContext(client.ctx, "Failed to Listen", slog.String(entity.Error, err.Error()))
		return err
	}

	return nil
}

func recoverer(c *fiber.Ctx) (err error) {
	ctx, span := otelx.Tracer().Start(c.UserContext(), "fiber:Recoverer")
	defer span.End()

	defer func() {
		if rvr := recover(); rvr != nil {
			stack := string(debug.Stack())
			err = fmt.Errorf("panic recovered: %v", rvr)
			span.RecordError(err, trace.WithAttributes(attribute.String("stack", stack)))
			slog.ErrorContext(ctx, "Panic Recovered",
				slog.String("error", err.Error()),
				slog.String("stack", stack),
			)

			// Set context for downstream handlers if needed
			c.SetUserContext(ctx)

			// Set response
			_ = c.Status(http.StatusInternalServerError).JSON(model.Response{
				Status:  http.StatusInternalServerError,
				Message: uerr.ErrInternalServer.Error(),
			})
		}
	}()

	c.SetUserContext(ctx)
	return c.Next()
}
