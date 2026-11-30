DROP TABLE IF EXISTS casbin_rule;
DROP TABLE IF EXISTS sys_audit_log_dept;
DROP TABLE IF EXISTS sys_audit_log;
DROP TABLE IF EXISTS sys_refresh_token;
DROP TABLE IF EXISTS sys_access_token;
DROP TABLE IF EXISTS sys_permission;
DROP TABLE IF EXISTS sys_role_dept;
DROP TABLE IF EXISTS sys_role;
DROP TABLE IF EXISTS sys_user_dept;
DROP TABLE IF EXISTS sys_dept;
DROP TABLE IF EXISTS sys_user;

-- The citext extension is intentionally left in place: other objects in the
-- same database may depend on it (ADR-0019).
