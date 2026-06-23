-- ==============================================
-- DROP TRIGGERS
-- ==============================================

DROP TRIGGER IF EXISTS users_set_updated_at ON users;
DROP TRIGGER IF EXISTS activity_logs_set_updated_at ON activity_logs;

-- ==============================================
-- DROP TABLES (child first)
-- ==============================================

DROP TABLE IF EXISTS activity_logs;
DROP TABLE IF EXISTS users;

-- ==============================================
-- DROP FUNCTIONS
-- ==============================================

DROP FUNCTION IF EXISTS set_updated_at;

-- ==============================================
-- DROP INDEXES (optional karena ikut drop table, tapi aman ditulis)
-- ==============================================

DROP INDEX IF EXISTS idx_activity_logs_user_id;
DROP INDEX IF EXISTS idx_activity_logs_entity;

-- ==============================================
-- DROP ENUM TYPES
-- ==============================================

DROP TYPE IF EXISTS log_action_type;
DROP TYPE IF EXISTS log_entity_type;
DROP TYPE IF EXISTS user_role;
DROP TYPE IF EXISTS user_order_column;
DROP TYPE IF EXISTS sort_order;

-- ==============================================
-- DROP EXTENSION (optional, hati-hati)
-- ==============================================

DROP EXTENSION IF EXISTS pgcrypto;