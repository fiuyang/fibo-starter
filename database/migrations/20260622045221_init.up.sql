-- ENUMS
CREATE TYPE user_role AS ENUM ('admin', 'cashier', 'manager');
CREATE TYPE user_order_column AS ENUM ('created_at', 'username', 'email');
CREATE TYPE sort_order AS ENUM ('asc', 'desc');
CREATE TYPE log_action_type AS ENUM (
  'CREATE', 'UPDATE', 'DELETE', 'CANCEL', 'APPLY_PROMOTION', 'PROCESS_PAYMENT'
);
CREATE TYPE log_entity_type AS ENUM (
  'PRODUCT', 'CATEGORY', 'PROMOTION', 'ORDER', 'USER'
);

-- TABLES
CREATE TABLE users (
   id UUID PRIMARY KEY,
   username VARCHAR(100) UNIQUE NOT NULL,
   email VARCHAR(255) UNIQUE NOT NULL,
   password VARCHAR(255) NOT NULL,
   created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
   updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
   avatar TEXT,
   role user_role NOT NULL,
   is_active BOOLEAN NOT NULL DEFAULT true,
   deleted_at TIMESTAMPTZ NULL,
   refresh_token TEXT
);

CREATE TABLE activity_logs (
   id UUID PRIMARY KEY,
   user_id UUID REFERENCES users(id) ON DELETE SET NULL,
   action_type log_action_type NOT NULL,
   entity_type log_entity_type NOT NULL,
   entity_id VARCHAR(255) NOT NULL,
   details JSONB,
   created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- INDEXES
CREATE INDEX idx_activity_logs_user_id ON activity_logs(user_id);
CREATE INDEX idx_activity_logs_entity ON activity_logs(entity_type, entity_id);


-- Automatically update updated_at on row update
CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = now();
RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Add triggers for tables with updated_at
DO $$
DECLARE
tbl TEXT;
BEGIN
FOR tbl IN
SELECT table_name
FROM information_schema.columns
WHERE column_name = 'updated_at'
  AND table_schema = 'public'
    LOOP
    EXECUTE format('
      CREATE TRIGGER %I_set_updated_at
      BEFORE UPDATE ON %I
      FOR EACH ROW
      EXECUTE FUNCTION set_updated_at();
    ', tbl, tbl);
END LOOP;
END;
$$;

-- Default UUID generation for id columns
ALTER TABLE users ALTER COLUMN id SET DEFAULT gen_random_uuid();
ALTER TABLE activity_logs ALTER COLUMN id SET DEFAULT gen_random_uuid();

-- Enable pgcrypto for gen_random_uuid()
CREATE EXTENSION IF NOT EXISTS pgcrypto;