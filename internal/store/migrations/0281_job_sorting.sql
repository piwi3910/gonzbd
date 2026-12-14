-- What sorting needs to know about a job (GONZBD-191).
--   jobs.via_api       1 when another tool added the job through the SABnzbd API or the native API
--                      with a key or token; the GUI, the watched folder and RSS feeds are 0
--   jobs.output_files  JSON [{"from":"<path in the staged tree>","to":"<path below output_path>"}] of
--                      the files a sorted job placed into a folder it may share with other jobs, written
--                      before the first file moves. Deleting the job removes only these files.
ALTER TABLE jobs ADD COLUMN via_api INTEGER NOT NULL DEFAULT 0;
ALTER TABLE jobs ADD COLUMN output_files TEXT NOT NULL DEFAULT '';
