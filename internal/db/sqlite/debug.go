// Copyright (C) 2025 The Syncthing Authors.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package sqlite

import (
	"context"
	"database/sql"
	"log/slog"

	"github.com/syncthing/syncthing/internal/slogutil"
)

func init() { slogutil.RegisterPackage("SQLite database") }

func dumpRow(baseName string, reason string, stmt string, row *sql.Row) {
	var value int
	if err := row.Err(); err != nil {
		slog.Warn("XXX: "+reason+": "+stmt+": error", slogutil.Error(err))
	} else if err := row.Scan(&value); err != nil {
		slog.Warn("XXX: "+reason+": "+stmt+": error", slogutil.Error(err))
	} else {
		slog.Warn("XXX: "+reason+": "+stmt+": ok", "db", baseName, "value", value)
	}

}

func _dumpRowViaDb(s *baseDB, reason string, stmt string) {
	row := s.sql.QueryRow(stmt)
	dumpRow(s.baseName, reason, stmt, row)
}

func _dumpRowViaConn(ctx context.Context, conn *sql.Conn, baseName string, reason string, stmt string) {
	row := conn.QueryRowContext(ctx, stmt)
	dumpRow(baseName, reason, stmt, row)
}

func dumpRowsViaDb(s *baseDB, reason string) {
	_dumpRowViaDb(s, reason, "PRAGMA mmap_size")
	_dumpRowViaDb(s, reason, "PRAGMA cache_size")
}

func dumpRowsViaConn(ctx context.Context, conn *sql.Conn, baseName string, reason string) {
	_dumpRowViaConn(ctx, conn, baseName, reason, "PRAGMA mmap_size")
	_dumpRowViaConn(ctx, conn, baseName, reason, "PRAGMA cache_size")
}
