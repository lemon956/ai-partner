ALTER TABLE auth_sessions DROP CONSTRAINT IF EXISTS auth_sessions_kind_check;
ALTER TABLE auth_sessions ADD CONSTRAINT auth_sessions_kind_check
    CHECK (kind IN ('browser', 'device', 'bridge', 'admin'));
-- Old bridge tickets were issued without an administrator scope.
DELETE FROM auth_sessions WHERE kind='bridge';
