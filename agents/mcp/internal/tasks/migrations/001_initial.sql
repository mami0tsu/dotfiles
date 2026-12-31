CREATE TABLE runs (
 id TEXT PRIMARY KEY, agent TEXT NOT NULL, token_hash TEXT UNIQUE,
 thread TEXT, block TEXT, claimed_at INTEGER
);
INSERT INTO runs(id,agent) VALUES ('home','codex');
CREATE TABLE tasks (
 id TEXT PRIMARY KEY, run TEXT UNIQUE NOT NULL REFERENCES runs,
 repo TEXT NOT NULL, instructions TEXT NOT NULL, criteria TEXT NOT NULL,
 status TEXT NOT NULL DEFAULT 'assigned'
);
CREATE TABLE submissions (
 id TEXT PRIMARY KEY, run TEXT NOT NULL REFERENCES runs, diff TEXT NOT NULL, checks TEXT NOT NULL
);
CREATE TABLE requests (
 id TEXT PRIMARY KEY, run TEXT NOT NULL REFERENCES runs, kind TEXT NOT NULL,
 body TEXT NOT NULL, submission TEXT UNIQUE REFERENCES submissions,
 state TEXT NOT NULL, answer TEXT, actor TEXT, deadline INTEGER
);
CREATE UNIQUE INDEX pending ON requests(run)
 WHERE state IN ('draft','review','human') AND kind != 'permission';
CREATE TABLE events (
 id TEXT PRIMARY KEY, recipient TEXT NOT NULL REFERENCES runs, kind TEXT NOT NULL,
 target TEXT NOT NULL, payload TEXT NOT NULL, processed INTEGER,
 UNIQUE(recipient,kind,target)
);
CREATE INDEX unread ON events(recipient) WHERE processed IS NULL;
CREATE TABLE operations (
 actor TEXT NOT NULL, id TEXT NOT NULL, fingerprint TEXT NOT NULL, result TEXT NOT NULL,
 PRIMARY KEY(actor,id)
);
PRAGMA user_version=1;
