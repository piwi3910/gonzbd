-- Metalink downloads (GONZBD-225, GONZBD-ADR-19). A job of kind 'http' made from a Metalink file keeps
-- the mirrors, the whole-file hashes and the piece hashes of its file as JSON next to its address
-- (the addresses may carry a token, so the backup treats the column as a secret), and which mirrors
-- were dropped for good, so a restart does not ask them again. The verified pieces are the chunk
-- bitmap of the job (a chunk is a whole number of pieces and is marked only after its pieces matched).
ALTER TABLE job_http ADD COLUMN metalink     TEXT NOT NULL DEFAULT '';
ALTER TABLE job_http ADD COLUMN mirror_state TEXT NOT NULL DEFAULT '';
