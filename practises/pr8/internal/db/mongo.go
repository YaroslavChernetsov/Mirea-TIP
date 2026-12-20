package db

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func Connect(ctx context.Context, uri string) (*mongo.Client, error) {
	c, e := mongo.Connect(options.Client().ApplyURI(uri).SetTimeout(4 * time.Second))
	if e != nil {
		return nil, e
	}
	if e = c.Ping(ctx, nil); e != nil {
		c.Disconnect(ctx)
		return nil, e
	}
	return c, nil
}
