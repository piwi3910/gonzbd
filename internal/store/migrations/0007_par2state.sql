-- PAR2 state of a job as the download engine saw it, read by the
-- post-processing verify and repair stages (GONZBD-98, -46, -47).
CREATE TABLE job_par2 (
    job_id              TEXT PRIMARY KEY REFERENCES jobs(id) ON DELETE CASCADE,
    has_par2            INTEGER NOT NULL DEFAULT 0, -- the NZB contains a PAR2 set
    inline_complete     INTEGER NOT NULL DEFAULT 0, -- every slice was CRC-verified inline during download
    total_blocks        INTEGER NOT NULL DEFAULT 0, -- input slices in the set
    bad_blocks          INTEGER NOT NULL DEFAULT 0, -- missing or damaged slices found inline
    recovery_available  INTEGER NOT NULL DEFAULT 0, -- recovery slices listed in the NZB
    recovery_fetched    INTEGER NOT NULL DEFAULT 0, -- recovery slices downloaded so far
    updated_at          TEXT NOT NULL
);
