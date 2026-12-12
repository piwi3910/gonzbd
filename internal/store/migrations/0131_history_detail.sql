-- History screen (GONZBD-131): what the failure details of a finished job show.
--   job_missing  per server, how many articles it reported missing for a job,
--                written when the download phase ends. server_name is a
--                snapshot so the row still reads well after the server is gone.
--   job_client   which client added the job through the SABnzbd API (Sonarr,
--                Radarr, ...), from its User-Agent; absent for UI and URL adds.
CREATE TABLE job_missing (
	job_id      TEXT NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
	server_id   TEXT NOT NULL,
	server_name TEXT NOT NULL,
	missing     INTEGER NOT NULL,
	total       INTEGER NOT NULL,
	PRIMARY KEY (job_id, server_id)
);

CREATE TABLE job_client (
	job_id TEXT PRIMARY KEY REFERENCES jobs(id) ON DELETE CASCADE,
	client TEXT NOT NULL
);
