-- Domains now belong to an account and not to a shelf. A shelf may sit on one of
-- its owner's domains: on the root (no path) or under a path. Without a domain it
-- sits under a path on the instance, as before.
CREATE TABLE IF NOT EXISTS `custom_domain` (
    id CHAR(36) NOT NULL,
    user_id CHAR(36) NOT NULL,
    name VARCHAR(255) NOT NULL,
    -- What an external controller reported, empty state = nothing yet.
    state VARCHAR(16) NOT NULL DEFAULT '',
    reason VARCHAR(64) NOT NULL DEFAULT '',
    message VARCHAR(1024) NOT NULL DEFAULT '',
    records VARCHAR(4096) NOT NULL DEFAULT '',
    updated_at BIGINT NOT NULL DEFAULT 0,
    -- NULL unless ready, so the unique index only constrains the ready domains.
    ready_name VARCHAR(255) GENERATED ALWAYS AS (CASE WHEN state = 'ready' THEN name END) STORED,
    CONSTRAINT pk_custom_domain PRIMARY KEY (id),
    CONSTRAINT uq_custom_domain_user_name UNIQUE (user_id, name),
    CONSTRAINT uq_custom_domain_ready UNIQUE (ready_name),
    KEY idx_custom_domain_name (name),
    CONSTRAINT fk_custom_domain_user FOREIGN KEY (user_id) REFERENCES `user`(id) ON DELETE CASCADE
);

-- One domain per owner and name. It takes the id of one of its shelves (the ready
-- one if there is one), which also keeps the creation time inside the UUIDv7.
INSERT INTO `custom_domain` (id, user_id, name, state, reason, message, records, updated_at)
SELECT id, user_id, domain, domain_state, domain_reason, domain_message, domain_records, domain_updated_at
FROM (
    SELECT *, ROW_NUMBER() OVER (PARTITION BY user_id, domain ORDER BY (domain_state = 'ready') DESC, id) AS position
    FROM `shelf`
    WHERE domain IS NOT NULL
) ranked
WHERE position = 1;

ALTER TABLE `shelf` ADD COLUMN domain_id CHAR(36) NULL;
ALTER TABLE `shelf` ADD CONSTRAINT fk_shelf_domain FOREIGN KEY (domain_id) REFERENCES `custom_domain`(id) ON DELETE SET NULL;

UPDATE `shelf` s JOIN `custom_domain` d ON s.user_id = d.user_id AND s.domain = d.name SET s.domain_id = d.id;

-- The foreign key on user_id needs an index of its own before this one goes.
CREATE INDEX idx_shelf_user ON `shelf` (user_id);
ALTER TABLE `shelf` DROP INDEX uq_shelf_user_path;

-- A shelf that had a domain stays on its root. Only one can: a second shelf of the
-- same owner on the same domain (possible with requireReady) gets a path there.
UPDATE `shelf` SET path = CASE WHEN id = domain_id THEN NULL ELSE CONCAT('shelf-', RIGHT(TRIM(id), 12)) END
WHERE domain_id IS NOT NULL;

DROP INDEX uq_shelf_domain_ready ON `shelf`;
ALTER TABLE `shelf` DROP COLUMN domain_ready;
DROP INDEX idx_shelf_domain ON `shelf`;
ALTER TABLE `shelf` DROP COLUMN domain, DROP COLUMN domain_state, DROP COLUMN domain_reason,
    DROP COLUMN domain_message, DROP COLUMN domain_records, DROP COLUMN domain_updated_at;

-- Paths are unique per owner on the instance, and per domain on a domain, where
-- the empty path is the root. The columns are NULL where a rule does not apply.
-- They are virtual because domain_id is set to NULL by its foreign key.
ALTER TABLE `shelf` ADD COLUMN instance_location VARCHAR(300)
    GENERATED ALWAYS AS (CASE WHEN domain_id IS NULL THEN CONCAT(user_id, '/', path) END) VIRTUAL;
ALTER TABLE `shelf` ADD COLUMN domain_location VARCHAR(300)
    GENERATED ALWAYS AS (CASE WHEN domain_id IS NOT NULL THEN CONCAT(domain_id, '/', LOWER(COALESCE(path, ''))) END) VIRTUAL;
CREATE UNIQUE INDEX uq_shelf_user_path ON `shelf` (instance_location);
CREATE UNIQUE INDEX uq_shelf_domain_path ON `shelf` (domain_location);
