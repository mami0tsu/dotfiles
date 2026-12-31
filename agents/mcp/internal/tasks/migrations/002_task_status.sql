-- Only tasks changes. Requests keep their draft state until the worker stops.
CREATE TABLE tasks_v2 (
 id TEXT PRIMARY KEY, run TEXT UNIQUE NOT NULL REFERENCES runs,
 repo TEXT NOT NULL, instructions TEXT NOT NULL, criteria TEXT NOT NULL,
 status TEXT NOT NULL DEFAULT 'assigned'
   CHECK (status IN ('assigned','started','blocked','interrupted','completed'))
);
INSERT INTO tasks_v2 (id,run,repo,instructions,criteria,status)
SELECT id,run,repo,instructions,criteria,
 CASE status
   WHEN 'assigned' THEN 'assigned'
   WHEN 'working' THEN 'started'
   WHEN 'draft' THEN 'started'
   WHEN 'waiting' THEN 'blocked'
   WHEN 'attention' THEN 'interrupted'
   WHEN 'done' THEN 'completed'
 END
FROM tasks;
DROP TABLE tasks;
ALTER TABLE tasks_v2 RENAME TO tasks;
PRAGMA user_version=2;
