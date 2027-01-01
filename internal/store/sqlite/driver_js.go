//go:build js

package sqlite

import (
	// SQLite for the browser demo: modernc.org/sqlite does not build for
	// js/wasm.
	_ "github.com/ncruces/go-sqlite3/driver"
	_ "github.com/ncruces/go-sqlite3/vfs/memdb"
)

// DriverName is the database/sql driver in use.
const DriverName = "sqlite3"

// In the browser the database lives in memory and is lost on reload. The
// memdb VFS shares one database between connections only for a path that
// starts with "/". WAL and synchronous mean nothing in memory.
func dsn(path string, readOnly bool) string {
	s := "file:" + path +
		"?vfs=memdb" +
		"&_pragma=foreign_keys(1)" +
		"&_pragma=busy_timeout(5000)" +
		"&_txlock=immediate"
	if readOnly {
		s += "&_pragma=query_only(1)"
	}
	return s
}

// dsnSnapshot opens a database read-only without changing it.
func dsnSnapshot(path string) string {
	return "file:" + path + "?vfs=memdb&_pragma=query_only(1)&_pragma=foreign_keys(1)"
}
