BEGIN;

ALTER TABLE feeder_details RENAME TO feedings;
ALTER SEQUENCE feeder_details_id_seq RENAME TO feedings_id_seq;
ALTER TABLE feedings RENAME CONSTRAINT feeder_details_pkey TO pk_feedings;
ALTER TABLE feedings RENAME COLUMN feed_at TO requested_at;

ALTER TABLE feedings
  ADD COLUMN feeder_id BIGINT NOT NULL,
  ADD COLUMN request_id UUID NOT NULL,
  ADD COLUMN portions SMALLINT NOT NULL DEFAULT 1,
  ADD COLUMN status VARCHAR(10) NOT NULL DEFAULT 'pending',
  ADD COLUMN error VARCHAR(50) NULL,
  ADD COLUMN completed_at TIMESTAMPTZ NULL,
  ADD CONSTRAINT fk_feedings_feeder FOREIGN KEY (feeder_id) REFERENCES feeders(id),
  ADD CONSTRAINT uq_feedings_request_id UNIQUE (request_id),
  ADD CONSTRAINT ck_feedings_portions CHECK (portions BETWEEN 1 AND 10),
  ADD CONSTRAINT ck_feedings_status CHECK (status IN ('pending', 'done', 'failed'));

CREATE INDEX idx_feedings_feeder_requested_at ON feedings (feeder_id, requested_at DESC);
CREATE INDEX idx_feedings_pending_requested_at ON feedings (requested_at) WHERE status = 'pending';

DROP INDEX uq_feeders_mac;
ALTER TABLE feeders ALTER COLUMN mac_address TYPE MACADDR USING trim(mac_address)::macaddr;
CREATE UNIQUE INDEX uq_feeders_mac ON feeders (mac_address) WHERE deleted_at IS NULL;

ALTER TABLE feeders
  ADD COLUMN online BOOLEAN NOT NULL DEFAULT false,
  ADD COLUMN last_seen_at TIMESTAMPTZ NULL,
  ADD COLUMN firmware_version VARCHAR(32) NULL;

COMMIT;
