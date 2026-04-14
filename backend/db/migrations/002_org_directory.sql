CREATE TABLE org_directory_users (
  user_id BIGINT PRIMARY KEY,
  user_name VARCHAR(100) NOT NULL,
  is_active BOOLEAN NOT NULL DEFAULT TRUE,
  allow_named_survey BOOLEAN NOT NULL DEFAULT TRUE,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

CREATE TABLE org_directory_memberships (
  user_id BIGINT NOT NULL,
  org_id VARCHAR(64) NOT NULL,
  org_name VARCHAR(128) NOT NULL,
  is_primary BOOLEAN NOT NULL DEFAULT FALSE,
  is_active BOOLEAN NOT NULL DEFAULT TRUE,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (user_id, org_id)
);

CREATE INDEX idx_org_directory_memberships_org_id
  ON org_directory_memberships (org_id, is_active, user_id);

CREATE INDEX idx_org_directory_memberships_user_primary
  ON org_directory_memberships (user_id, is_primary, org_id);
