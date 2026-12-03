package config

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/dennis-dko/timepulse/internal/infrastructure/persistence/sqldb"
)

// Contents is what a database holds, said the way the next start's migrations
// would meet it.
type Contents string

// What a database can hold. Two can be switched to as they are, two only once
// somebody has said so, and two not at all.
const (
	// ContentsCurrent is this version's own schema.
	ContentsCurrent Contents = "current"

	// ContentsOlder is an earlier version's schema, which the next start brings up
	// to this one - after which the earlier version can no longer use it.
	ContentsOlder Contents = "older"

	// ContentsNewer is a later version's schema. GoFr runs only the migrations
	// above the newest one applied, so the start runs nothing and this version
	// meets tables it was not written for, without a word in the log.
	ContentsNewer Contents = "newer"

	// ContentsEmpty holds no tables but GoFr's own bookkeeping: the next start
	// sets up a new installation there, with none of the accounts, projects or
	// hours of the one in use.
	ContentsEmpty Contents = "empty"

	// ContentsMissing is a SQLite file that does not exist yet, which the next
	// start creates as a new, empty installation - and which a mistyped name
	// looks exactly like.
	ContentsMissing Contents = "missing"

	// ContentsForeign holds tables that are not TimePulse's. The first migration
	// creates a table under a name already taken, GoFr rolls it back and ends the
	// process, and the installation does not come back to be put right.
	ContentsForeign Contents = "foreign"
)

// Chain is what this binary's migration chain says about any database: the
// version every TimePulse database records first, and the newest one it carries.
type Chain struct {
	first, newest int64
}

// NewChain reads both bounds out of the chain's versions, so that nobody hands
// the two over the wrong way round.
func NewChain(versions []int64) Chain {
	if len(versions) == 0 {
		return Chain{}
	}

	return Chain{first: slices.Min(versions), newest: slices.Max(versions)}
}

// gofrsOwn are the tables GoFr's migrator keeps for itself. It creates both
// before the first migration runs, so a database holding nothing else has had
// nothing set up in it.
var gofrsOwn = []string{"gofr_migrations", "gofr_migration_locks"}

// InspectDatasource tries a connection and says what the database behind it
// holds, measured against chain.
//
// It creates nothing. The probe opens a SQLite file the way the driver does, and
// the driver creates one that is not there - so a mistyped name passed every
// check, and the next start set up a new, empty installation in a file nobody
// meant to name. A file that is not there is reported as missing instead, once
// the folder it would be made in is known to exist: a start that cannot make the
// file ends on it.
//
// Misreading is not asked here, because the restart does not ask it - main does
// not either, and refuses nothing it would let through. A connection somebody is
// choosing goes through ChooseDatasource.
func InspectDatasource(ctx context.Context, ds Datasource, chain Chain) (Contents, error) {
	if err := ds.Validate(); err != nil {
		return "", err
	}

	if strings.EqualFold(ds.Dialect, sqldb.DialectSQLite) {
		file := sqliteFile(ds)

		if _, err := os.Stat(file); errors.Is(err, os.ErrNotExist) {
			folder := filepath.Dir(file)

			if info, err := os.Stat(folder); err != nil || !info.IsDir() {
				return "", fmt.Errorf("cannot reach the database: the folder %s it would be made in does not exist", folder)
			}

			return ContentsMissing, nil
		}
	}

	db, err := openAndProbe(ctx, ds)
	if err != nil {
		return "", err
	}

	defer func() { _ = db.Close() }()

	readCtx, cancel := context.WithTimeout(ctx, testTimeout)
	defer cancel()

	return contentsOf(readCtx, db, strings.ToLower(ds.Dialect), chain)
}

// ChooseDatasource is InspectDatasource for a connection somebody is choosing,
// which first refuses one the driver would read otherwise than it was typed - as
// TestDatasource does, and for the same reason.
func ChooseDatasource(ctx context.Context, ds Datasource, chain Chain) (Contents, error) {
	if err := ds.Validate(); err != nil {
		return "", err
	}

	if err := Misreading(ds); err != nil {
		return "", err
	}

	return InspectDatasource(ctx, ds, chain)
}

// contentsOf reads which of the kinds a database is.
//
// Tables without a migrations table of their own are foreign whatever the chain
// says, so that a chain nobody attached cannot pass another application's
// database as this version's: with no first migration to compare, every
// TimePulse database reads as foreign too, which is loud rather than wrong.
func contentsOf(ctx context.Context, db sqldb.DB, dialect string, chain Chain) (Contents, error) {
	tables, err := sqldb.Tables(ctx, db, dialect)
	if err != nil {
		return "", fmt.Errorf("connected, but the tables could not be read: %w", err)
	}

	gofrs := func(name string) bool {
		return slices.ContainsFunc(gofrsOwn, func(own string) bool { return strings.EqualFold(own, name) })
	}

	recordsMigrations := slices.ContainsFunc(tables, func(name string) bool {
		return strings.EqualFold(name, "gofr_migrations")
	})
	holdsOthers := slices.ContainsFunc(tables, func(name string) bool { return !gofrs(name) })

	var first, newest int64

	if recordsMigrations {
		if first, err = sqldb.FirstMigration(ctx, db); err != nil {
			return "", err
		}

		if newest, err = sqldb.SchemaVersion(ctx, db); err != nil {
			return "", err
		}
	}

	switch {
	case !holdsOthers && newest == 0:
		return ContentsEmpty, nil
	case !holdsOthers, !recordsMigrations, first != chain.first:
		// Migrations recorded with none of their tables is a database nothing
		// could start on either.
		return ContentsForeign, nil
	case newest > chain.newest:
		return ContentsNewer, nil
	case newest < chain.newest:
		return ContentsOlder, nil
	default:
		return ContentsCurrent, nil
	}
}

// sqliteFile is the file a SQLite connection names, as GoFr spells it: the name
// with one .db at its end, relative to the working directory.
func sqliteFile(ds Datasource) string {
	return strings.TrimSuffix(ds.Name, ".db") + ".db"
}
