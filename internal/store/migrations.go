package store

// schema is the set of embedded SQL statements executed at startup.
const schema = `
CREATE TABLE IF NOT EXISTS packages (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL UNIQUE,
	created_at DATETIME NOT NULL,
	updated_at DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS versions (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	package_id INTEGER NOT NULL REFERENCES packages(id),
	version TEXT NOT NULL,
	major INTEGER NOT NULL,
	minor INTEGER NOT NULL,
	patch INTEGER NOT NULL,
	pre_release TEXT NOT NULL DEFAULT '',
	build TEXT NOT NULL DEFAULT '',
	state TEXT NOT NULL DEFAULT 'active',
	published_at DATETIME NOT NULL,
	yanked_at DATETIME,
	UNIQUE (package_id, version)
);

CREATE INDEX IF NOT EXISTS idx_versions_package ON versions(package_id);

CREATE TABLE IF NOT EXISTS dependencies (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	version_id INTEGER NOT NULL REFERENCES versions(id),
	package_name TEXT NOT NULL,
	version_constraint TEXT NOT NULL,
	created_at DATETIME NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_dependencies_version ON dependencies(version_id);

CREATE TABLE IF NOT EXISTS audit_logs (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	action TEXT NOT NULL,
	package_name TEXT NOT NULL,
	version TEXT NOT NULL,
	actor TEXT NOT NULL DEFAULT '',
	detail TEXT NOT NULL DEFAULT '',
	created_at DATETIME NOT NULL
);
`
