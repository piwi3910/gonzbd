-- Actions on a push notification (GONZBD-239).
--   push_subscriptions.user_id  the user whose browser subscribed. An action token is made for that
--                               user and checked against their role when it is used. 0 means the device
--                               subscribed before this existed: it gets notifications without
--                               actions until it subscribes again.
--   push_action_tokens          the ids of action tokens that were used, with their expiry. A token
--                               works once; a row is dropped after its token has expired, when it
--                               cannot be replayed any more.
-- The key the tokens are signed with is the setting auth.push_action_secret, sealed in backups like
-- the other secrets. Only the main process writes these.
ALTER TABLE push_subscriptions ADD COLUMN user_id INTEGER NOT NULL DEFAULT 0;

CREATE TABLE push_action_tokens (
	id      TEXT PRIMARY KEY,
	exp     TEXT NOT NULL,
	used_at TEXT NOT NULL
);
CREATE INDEX push_action_tokens_exp ON push_action_tokens(exp);
