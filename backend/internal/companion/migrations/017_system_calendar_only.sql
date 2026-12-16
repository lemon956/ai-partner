-- Keep historical data, but retire all user-managed independent timers and
-- unsent deliveries. No system calendar entry is invented or written here.
UPDATE reminders SET status='cancelled',next_run_at=NULL,version=version+1,updated_at=now()
WHERE origin='user' AND status='active';
UPDATE notification_outbox SET state='cancelled',lease_until=NULL,lease_token=NULL,updated_at=now()
WHERE state IN ('pending','sending') AND notification_id IN (
 SELECT n.id FROM notifications n JOIN reminders r ON r.id=n.reminder_id WHERE r.origin='user'
);
