// Package resume defines domain data models, repository interfaces, and services for resume data.
package resume

import (
	"context"
	"fmt"

	"github.com/nawaphonOHM/whatever/v3/pkg/logging"
	"github.com/nawaphonOHM/whatever/v3/pkg/mongodb"
)

type cursor interface {
	Next(context.Context) bool
	Decode(any) error
	Err() error
	Close(context.Context) error
}

func closeCursor(ctx context.Context, cur cursor, collection string, logError handlerLogFunc) {
	err := cur.Close(ctx)
	if err == nil {
		return
	}
	logCtx := ctx
	if logCtx == nil {
		logCtx = context.Background()
	}
	logError(logCtx, "MongoDB cursor close failed",
		"operation", "close_cursor",
		"collection", collection,
		"error", sanitizeError(err),
	)
}

func advanceCursor(ctx context.Context, cur cursor) error {
	if !cur.Next(ctx) {
		if err := cur.Err(); err != nil {
			return err
		}
		return ErrNotFound
	}
	return nil
}

func fetchCursor(ctx context.Context, client *mongodb.Client, name string) (cursor, error) {
	if client == nil {
		return nil, mongodb.ErrNilClient
	}
	coll := client.Collection(name)
	if coll == nil {
		return nil, mongodb.ErrNilClient
	}
	pipeline := []map[string]any{
		{"$sort": map[string]int{"version": -1}},
		{"$limit": 1},
	}
	return coll.Aggregate(ctx, pipeline)
}

func fetchCursorByVersion(ctx context.Context, client *mongodb.Client, name string, version int32) (cursor, error) {
	if client == nil {
		return nil, mongodb.ErrNilClient
	}
	coll := client.Collection(name)
	if coll == nil {
		return nil, mongodb.ErrNilClient
	}
	pipeline := []map[string]any{
		{"$match": map[string]any{"version": version}},
		{"$limit": 1},
	}
	return coll.Aggregate(ctx, pipeline)
}

func decodeCursor[T any](ctx context.Context, cur cursor, collection string, logError handlerLogFunc) (*T, error) {
	defer closeCursor(ctx, cur, collection, logError)
	if err := advanceCursor(ctx, cur); err != nil {
		return nil, fmt.Errorf("iterate cursor for collection %q: %w", collection, err)
	}
	var doc Document[T]
	if err := cur.Decode(&doc); err != nil {
		return nil, fmt.Errorf("decode document from collection %q: %w", collection, err)
	}
	return &doc.Value, nil
}

func queryLatest[T any](ctx context.Context, client *mongodb.Client, name string) (*T, error) {
	cur, err := fetchCursor(ctx, client, name)
	if err != nil {
		return nil, fmt.Errorf("aggregate collection %q: %w", name, err)
	}
	return decodeCursor[T](ctx, cur, name, logging.ErrorContext)
}

func queryByVersion[T any](ctx context.Context, client *mongodb.Client, name string, version int32) (*T, error) {
	cur, err := fetchCursorByVersion(ctx, client, name, version)
	if err != nil {
		return nil, fmt.Errorf("aggregate collection %q: %w", name, err)
	}
	return decodeCursor[T](ctx, cur, name, logging.ErrorContext)
}
