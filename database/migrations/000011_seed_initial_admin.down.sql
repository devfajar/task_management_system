-- 000011_seed_initial_admin.down.sql
DELETE FROM user_roles WHERE user_id = '9014c55b-d478-4967-8206-bf188e5ba37b';
DELETE FROM users WHERE id = '9014c55b-d478-4967-8206-bf188e5ba37b';
DELETE FROM role_permissions WHERE role_id IN (SELECT id FROM roles WHERE key = 'admin');
DELETE FROM roles WHERE key = 'admin';
