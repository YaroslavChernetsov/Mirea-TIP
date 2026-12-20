//go:build containers

package integration

import (
	"context"
	"crypto/rand"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func TestContainer(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	pg, e := postgres.Run(ctx, "postgres:18-alpine", postgres.WithDatabase("notes_test"), postgres.WithUsername("lab"), postgres.WithPassword(rand.Text()), postgres.BasicWaitStrategies())
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if e := pg.Terminate(ctx); e != nil {
			t.Error(e)
		}
	}()
	dsn, e := pg.ConnectionString(ctx, "sslmode=disable")
	if e != nil {
		t.Fatal(e)
	}
	t.Run("CRUD", func(t *testing.T) { crud(t, prepare(t, dsn)) })
}
