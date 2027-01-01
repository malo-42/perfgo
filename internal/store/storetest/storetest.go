// Package storetest opens throwaway PostgreSQL databases for the tests of
// the packages that use the store.
package storetest

import (
	"context"
	"crypto/rand"
	"net/url"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/malo-42/perfgo/v2/internal/store"
)

// EnvURL is the variable that enables the database tests. It points at a
// PostgreSQL server where the user can create databases, like
// postgres://perfgo:***@localhost:5432/perfgo.
const EnvURL = "PERFGO_TEST_DATABASE_URL"

const legacyEnvURL = "BENCHWATCH_TEST_DATABASE_URL"

// AdminURL returns the test server URL. The new variable wins; the legacy
// name keeps existing development and CI setups from silently skipping tests.
func AdminURL() string {
	if admin := os.Getenv(EnvURL); admin != "" {
		return admin
	}
	return os.Getenv(legacyEnvURL)
}

// New returns a store on a new database with every migration applied,
// dropped at the end of the test. The test is skipped with -short or when
// PERFGO_TEST_DATABASE_URL is not set.
func New(t testing.TB) *store.Store {
	t.Helper()
	s, err := store.Open(t.Context(), URL(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	if _, err := s.Migrate(t.Context()); err != nil {
		t.Fatal(err)
	}
	return s
}

// URL creates a new, empty database, dropped at the end of the test, and
// returns its URL. The test is skipped like with New.
func URL(t testing.TB) string {
	t.Helper()
	if testing.Short() {
		t.Skip("database test skipped with -short")
	}
	admin := AdminURL()
	if admin == "" {
		t.Skip("database test skipped: " + EnvURL + " or " + legacyEnvURL + " is not set")
	}
	conn, err := pgx.Connect(t.Context(), admin)
	if err != nil {
		t.Fatal(err)
	}
	name := "perfgotest_" + rand.Text()[:12]
	ident := pgx.Identifier{name}.Sanitize()
	if _, err := conn.Exec(t.Context(), "CREATE DATABASE "+ident); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		// t.Context() is already cancelled when cleanups run.
		ctx := context.Background()
		if _, err := conn.Exec(ctx, "DROP DATABASE IF EXISTS "+ident+" WITH (FORCE)"); err != nil {
			t.Error(err)
		}
		if err := conn.Close(ctx); err != nil {
			t.Error(err)
		}
	})

	u, err := url.Parse(admin)
	if err != nil {
		t.Fatalf("%s must be a URL: %v", EnvURL, err)
	}
	u.Path = "/" + name
	return u.String()
}
