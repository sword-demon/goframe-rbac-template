CREATE TABLE IF NOT EXISTS sys_region (
  code CHAR(6) NOT NULL PRIMARY KEY,
  parent_code CHAR(6) NOT NULL DEFAULT '000000',
  name VARCHAR(64) NOT NULL,
  level SMALLINT NOT NULL,
  sort INTEGER NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_region_parent ON sys_region (parent_code);
CREATE INDEX idx_region_level ON sys_region (level);
