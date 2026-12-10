-- History view (GONZBD-75): the history lists terminal jobs newest first and
-- filters them by state, category and finish time. These indexes keep those
-- queries off a full scan of the jobs table once history holds thousands of rows.
CREATE INDEX jobs_state_updated ON jobs(state, updated_at DESC);
CREATE INDEX jobs_category_updated ON jobs(category, updated_at DESC);
