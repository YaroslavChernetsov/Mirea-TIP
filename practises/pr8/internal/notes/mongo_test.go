package notes

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/Dilvi/Mirea-TIP/practises/pr8/internal/db"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestMongoPages(t *testing.T) {
	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		t.Skip("set MONGO_URI")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	c, err := db.Connect(ctx, uri)
	if err != nil {
		t.Fatal("MongoDB unavailable")
	}
	defer c.Disconnect(ctx)
	database := c.Database("pr8_test_" + bson.NewObjectID().Hex())
	defer func() {
		if err := database.Drop(ctx); err != nil {
			t.Error(err)
		}
	}()
	r, err := Open(ctx, database)
	if err != nil {
		t.Fatal(err)
	}
	for _, title := range []string{"One", "Two", "Three"} {
		if _, err = r.Create(ctx, title, "abc"); err != nil {
			t.Fatal(err)
		}
	}
	first, err := r.List(ctx, "", "", 1, 0)
	if err != nil || len(first) != 1 || first[0].Title != "Three" {
		t.Fatal(first, err)
	}
	next, err := r.List(ctx, "", first[0].ID.Hex(), 1, 0)
	if err != nil || len(next) != 1 || next[0].Title != "Two" {
		t.Fatal(next, err)
	}
	offset, err := r.List(ctx, "", "", 1, 1)
	if err != nil || len(offset) != 1 || offset[0].ID != next[0].ID {
		t.Fatal(offset, err)
	}
}
