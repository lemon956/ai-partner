CREATE TABLE calendar_events (
 id TEXT PRIMARY KEY, title TEXT NOT NULL, description TEXT NOT NULL DEFAULT '',
 starts_at TIMESTAMPTZ NOT NULL, ends_at TIMESTAMPTZ NOT NULL, timezone TEXT NOT NULL,
 location TEXT NOT NULL DEFAULT '', target TEXT NOT NULL DEFAULT 'partner',
 external_id TEXT NOT NULL DEFAULT '', native_remind_minutes INTEGER, sync_state TEXT NOT NULL DEFAULT 'local',
 sync_error TEXT NOT NULL DEFAULT '', version INTEGER NOT NULL DEFAULT 1,
 status TEXT NOT NULL DEFAULT 'active' CHECK(status IN ('active','cancelled')),
 idempotency_key TEXT UNIQUE NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 CHECK(ends_at>starts_at)
);
CREATE TABLE reminders (
 id TEXT PRIMARY KEY, title TEXT NOT NULL, body TEXT NOT NULL DEFAULT '', timezone TEXT NOT NULL,
 schedule JSONB NOT NULL, next_run_at TIMESTAMPTZ,
 event_id TEXT REFERENCES calendar_events(id) ON DELETE SET NULL, offset_minutes INTEGER NOT NULL DEFAULT 0,
 channels JSONB NOT NULL DEFAULT '["in_app"]', status TEXT NOT NULL DEFAULT 'active' CHECK(status IN ('active','completed','cancelled')),
 version INTEGER NOT NULL DEFAULT 1, idempotency_key TEXT UNIQUE NOT NULL,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX reminders_due ON reminders(next_run_at) WHERE status='active';
CREATE TABLE reminder_occurrences (
 id TEXT PRIMARY KEY, reminder_id TEXT NOT NULL REFERENCES reminders(id) ON DELETE CASCADE,
 scheduled_at TIMESTAMPTZ NOT NULL, version INTEGER NOT NULL, state TEXT NOT NULL,
 UNIQUE(reminder_id,scheduled_at,version), created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE notifications (
 id TEXT PRIMARY KEY, occurrence_id TEXT REFERENCES reminder_occurrences(id) ON DELETE CASCADE,
 reminder_id TEXT REFERENCES reminders(id) ON DELETE CASCADE, title TEXT NOT NULL, body TEXT NOT NULL,
 scheduled_at TIMESTAMPTZ NOT NULL, read_at TIMESTAMPTZ, delayed BOOLEAN NOT NULL DEFAULT false,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(), UNIQUE(occurrence_id)
);
CREATE TABLE notification_outbox (
 id TEXT PRIMARY KEY, notification_id TEXT NOT NULL REFERENCES notifications(id) ON DELETE CASCADE,
 reminder_version INTEGER NOT NULL, channel TEXT NOT NULL, target TEXT NOT NULL DEFAULT '',
 state TEXT NOT NULL DEFAULT 'pending', attempts INTEGER NOT NULL DEFAULT 0,
 available_at TIMESTAMPTZ NOT NULL DEFAULT now(), lease_until TIMESTAMPTZ, lease_token TEXT,
 error TEXT NOT NULL DEFAULT '', updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 UNIQUE(notification_id,channel,target)
);
CREATE INDEX notification_outbox_due ON notification_outbox(available_at) WHERE state IN ('pending','sending');
CREATE TABLE push_subscriptions (
 id TEXT PRIMARY KEY, endpoint TEXT UNIQUE NOT NULL, subscription JSONB NOT NULL,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE tool_runs (
 id TEXT PRIMARY KEY, conversation_id TEXT REFERENCES conversations(id) ON DELETE SET NULL,
 message_id TEXT REFERENCES messages(id) ON DELETE SET NULL,
 name TEXT NOT NULL, state TEXT NOT NULL, arguments JSONB NOT NULL DEFAULT '{}',
 result JSONB NOT NULL DEFAULT '{}', error TEXT NOT NULL DEFAULT '',
 idempotency_key TEXT UNIQUE NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE devices (
 id TEXT PRIMARY KEY, name TEXT NOT NULL, platform TEXT NOT NULL,
 capabilities JSONB NOT NULL DEFAULT '[]', calendars JSONB NOT NULL DEFAULT '[]',
 last_seen_at TIMESTAMPTZ NOT NULL DEFAULT now(), created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE device_commands (
 id TEXT PRIMARY KEY, device_id TEXT NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
 event_id TEXT REFERENCES calendar_events(id) ON DELETE CASCADE, event_version INTEGER NOT NULL,
 action TEXT NOT NULL, arguments JSONB NOT NULL, state TEXT NOT NULL DEFAULT 'pending',
 lease_until TIMESTAMPTZ, lease_token TEXT, attempts INTEGER NOT NULL DEFAULT 0,
 result JSONB NOT NULL DEFAULT '{}', error TEXT NOT NULL DEFAULT '',
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 UNIQUE(device_id,event_id,event_version,action)
);
CREATE TABLE event_subscriptions (
 id TEXT PRIMARY KEY, reminder_id TEXT UNIQUE NOT NULL REFERENCES reminders(id) ON DELETE CASCADE,
 source TEXT NOT NULL, field TEXT NOT NULL DEFAULT '', expected JSONB,
 repeat BOOLEAN NOT NULL DEFAULT false, checkpoint JSONB, initialized BOOLEAN NOT NULL DEFAULT false,
 state TEXT NOT NULL DEFAULT 'active', next_check_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 error TEXT NOT NULL DEFAULT '', updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE received_events (
 source TEXT NOT NULL, event_id TEXT NOT NULL, received_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 PRIMARY KEY(source,event_id)
);
