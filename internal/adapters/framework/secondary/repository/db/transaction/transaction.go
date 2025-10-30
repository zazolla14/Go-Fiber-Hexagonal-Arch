package transaction

import (
	"context"
	"log/slog"

	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	"gitlab.edot.id/edot/core-api/sdk/sdk-otel-go/otelx"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
	"go.mongodb.org/mongo-driver/mongo/writeconcern"
)

func StartTransaction(ctx context.Context, mongoClient mongo.Client) (sessionContext mongo.SessionContext, err error) {
	ctx, span := otelx.Tracer().Start(ctx, "internal:adapters:framework:secondary:repository:db:transaction:StartTransaction")
	defer span.End()

	// mongo db session
	mongoSession, err := mongoClient.StartSession()
	if err != nil {
		slog.ErrorContext(ctx, "Failed to StartSession", slog.String(entity.Error, err.Error()))
		return nil, err
	}
	defer mongoSession.EndSession(ctx)

	sessionContext = mongo.NewSessionContext(ctx, mongoSession)

	err = mongoSession.StartTransaction()
	if err != nil {
		slog.ErrorContext(ctx, "Failed to StartTransaction", slog.String(entity.Error, err.Error()))
		return sessionContext, err
	}

	return
}

func CommitTransaction(ctx context.Context, sessionContext mongo.SessionContext) (err error) {
	ctx, span := otelx.Tracer().Start(ctx, "internal:adapters:framework:secondary:repository:db:transaction:CommitTransaction")
	defer span.End()

	err = sessionContext.CommitTransaction(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to CommitTransaction", slog.String(entity.Error, err.Error()))
		return err
	}
	return
}

func WithTransaction(ctx context.Context, mongoClient *mongo.Client, fn func(sessCtx mongo.SessionContext) error) (err error) {
	ctx, span := otelx.Tracer().Start(ctx, "internal:adapters:framework:secondary:repository:db:transaction:WithTransaction")
	defer span.End()

	if session := mongo.SessionFromContext(ctx); session != nil {
		sessCtx := mongo.NewSessionContext(ctx, session)
		return fn(sessCtx)
	}

	wc := writeconcern.Majority()
	rp := readpref.Primary()
	txnOptions := options.Transaction().
		SetWriteConcern(wc).
		SetReadPreference(rp)

	// Starts a session on the client
	session, err := mongoClient.StartSession()
	if err != nil {
		return err
	}
	// Defers ending the session after the transaction is committed or ended
	defer session.EndSession(ctx)

	_, err = session.WithTransaction(ctx, func(session mongo.SessionContext) (interface{}, error) {
		err := fn(session)
		if err != nil {
			return nil, err
		}
		return nil, nil
	}, txnOptions)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to StartTransaction", slog.String(entity.Error, err.Error()))
		return
	}

	return nil
}
