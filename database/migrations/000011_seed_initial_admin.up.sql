-- 000011_seed_initial_admin.up.sql
-- Automatic seed of initial administrator user, role, and permission grants

-- 1. Insert admin user with bcrypt cost 12 hash for 'password123'
INSERT INTO users (id, username, email, password, is_active, token_version)
VALUES (
  '9014c55b-d478-4967-8206-bf188e5ba37b',
  'admin',
  'admin@example.com',
  '$2b$12$vUsOKRUARVl6lKrnqpkG6eDc.ENBOZ5tVpCKnfJXqPWJCZgNmj2Ei',
  true,
  1
) ON CONFLICT ((LOWER(email))) DO UPDATE 
SET password = EXCLUDED.password;

-- 2. Create 'admin' role if not exists
INSERT INTO roles (id, key, name)
VALUES (
  gen_random_uuid(),
  'admin',
  'Administrator'
) ON CONFLICT (key) DO NOTHING;

-- 3. Grant all permissions to 'admin' role
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.key = 'admin'
ON CONFLICT DO NOTHING;

-- 4. Assign 'admin' role to admin user
INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id
FROM users u, roles r
WHERE LOWER(u.email) = 'admin@example.com' AND r.key = 'admin'
ON CONFLICT DO NOTHING;
