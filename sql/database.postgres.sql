BEGIN;

CREATE TABLE IF NOT EXISTS users (
  id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  name VARCHAR(100),
  email VARCHAR(255) NOT NULL,
  password_hash VARCHAR(255) NOT NULL,
  role VARCHAR(50) NOT NULL DEFAULT 'member',
  created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
  deleted_at TIMESTAMPTZ NULL
);

-- Emails are case-insensitive, and a deleted user's email can be reused
CREATE UNIQUE INDEX IF NOT EXISTS uq_users_email
  ON users (lower(email))
  WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS houses (
  id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  name VARCHAR(100),
  owner_user_id BIGINT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
  deleted_at TIMESTAMPTZ NULL,

  CONSTRAINT fk_houses_owner
    FOREIGN KEY (owner_user_id) REFERENCES users(id)
);

CREATE TABLE IF NOT EXISTS feeders (
  id BIGINT GENERATED ALWAYS AS IDENTITY,
  house_id BIGINT NOT NULL,
  mac_address MACADDR NOT NULL,
  name VARCHAR(100),
  pet_type VARCHAR(50),
  online BOOLEAN NOT NULL DEFAULT false,
  last_seen_at TIMESTAMPTZ NULL,
  firmware_version VARCHAR(32) NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
  deleted_at TIMESTAMPTZ NULL,

  CONSTRAINT pk_feeders PRIMARY KEY (id),
  CONSTRAINT fk_feeders_house
    FOREIGN KEY (house_id)
    REFERENCES houses(id)
);

-- A deleted feeder's MAC can be reused
CREATE UNIQUE INDEX IF NOT EXISTS uq_feeders_mac
  ON feeders (mac_address)
  WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS feedings (
  id BIGINT GENERATED ALWAYS AS IDENTITY,
  feeder_id BIGINT NOT NULL,
  request_id UUID NOT NULL,
  portions SMALLINT NOT NULL DEFAULT 1,
  status VARCHAR(10) NOT NULL DEFAULT 'pending',
  error VARCHAR(50) NULL,
  requested_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
  completed_at TIMESTAMPTZ NULL,

  CONSTRAINT pk_feedings PRIMARY KEY (id),
  CONSTRAINT uq_feedings_request_id UNIQUE (request_id),
  CONSTRAINT ck_feedings_portions CHECK (portions BETWEEN 1 AND 10),
  CONSTRAINT ck_feedings_status CHECK (status IN ('pending', 'done', 'failed')),
  CONSTRAINT fk_feedings_feeder
    FOREIGN KEY (feeder_id)
    REFERENCES feeders(id)
);

CREATE TABLE IF NOT EXISTS house_users (
  house_id BIGINT NOT NULL,
  user_id BIGINT NOT NULL,
  role VARCHAR(20) NOT NULL DEFAULT 'member',
  created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

  CONSTRAINT pk_house_users
    PRIMARY KEY (house_id, user_id),

  CONSTRAINT ck_house_users_role
    CHECK (role IN ('owner', 'admin', 'member')),

  CONSTRAINT fk_house_users_house
    FOREIGN KEY (house_id)
    REFERENCES houses(id)
    ON DELETE CASCADE
    ON UPDATE CASCADE,

  CONSTRAINT fk_house_users_user
    FOREIGN KEY (user_id)
    REFERENCES users(id)
    ON DELETE CASCADE
    ON UPDATE CASCADE
);

-- Postgres doesn't index foreign keys automatically, unlike MySQL
CREATE INDEX IF NOT EXISTS idx_houses_owner_user_id ON houses (owner_user_id);
CREATE INDEX IF NOT EXISTS idx_feeders_house_id ON feeders (house_id);
CREATE INDEX IF NOT EXISTS idx_house_users_user_id ON house_users (user_id);
CREATE INDEX IF NOT EXISTS idx_feedings_feeder_requested_at ON feedings (feeder_id, requested_at DESC);
CREATE INDEX IF NOT EXISTS idx_feedings_pending_requested_at ON feedings (requested_at) WHERE status = 'pending';

COMMIT;
