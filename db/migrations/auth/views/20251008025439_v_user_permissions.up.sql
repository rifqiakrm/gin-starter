CREATE VIEW auth.v_user_permissions AS
SELECT
    ur.user_id,
    p.key AS permission_key
FROM auth.user_roles ur
         JOIN auth.roles_permissions rp ON ur.role_id = rp.role_id
         JOIN auth.permissions p ON rp.permission_id = p.id
WHERE p.deleted_at IS NULL

UNION

SELECT
    up.user_id,
    p.key AS permission_key
FROM auth.user_permissions up
         JOIN auth.permissions p ON up.permission_id = p.id
WHERE p.deleted_at IS NULL;
