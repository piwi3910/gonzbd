-- Queue order between users (GONZBD-253): "position" is the queue as it is; "users" starts the
-- jobs of different users in turns, weighted by each user's priority weight (GONZBD-242).
ALTER TABLE queue_policy ADD COLUMN owner_order TEXT NOT NULL DEFAULT 'position' CHECK (owner_order IN ('position', 'users'));
