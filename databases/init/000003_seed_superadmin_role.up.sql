-- Platform-level role. The SuperAdmin account itself is bootstrapped from env
-- vars at app startup (SUPERADMIN_EMAIL / SUPERADMIN_PASSWORD) — no credentials
-- are committed here. A SuperAdmin manages all firms and their employees.
INSERT INTO roles (name, description) VALUES
    ('SuperAdmin', 'Platform administrator — manages all firms and their users')
ON CONFLICT (name) DO NOTHING;
