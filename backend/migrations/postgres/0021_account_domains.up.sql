-- Domains now belong to an account and not to a shelf. A shelf may sit on one of
-- its owner's domains: on the root (no path) or under a path. Without a domain it
-- sits under a path on the instance, as before.
CREATE TABLE IF NOT EXISTS "custom_domain" (
    id CHAR(36) NOT NULL,
    user_id CHAR(36) NOT NULL,
    name VARCHAR(255) NOT NULL,
    -- What an external controller reported, empty state = nothing yet.
    state VARCHAR(16) NOT NULL DEFAULT '',
    reason VARCHAR(64) NOT NULL DEFAULT '',
    message VARCHAR(1024) NOT NULL DEFAULT '',
    records VARCHAR(4096) NOT NULL DEFAULT '',
    updated_at BIGINT NOT NULL DEFAULT 0,
    CONSTRAINT pk_custom_domain PRIMARY KEY (id),
    CONSTRAINT uq_custom_domain_user_name UNIQUE (user_id, name),
    CONSTRAINT fk_custom_domain_user FOREIGN KEY (user_id) REFERENCES "user"(id) ON DELETE CASCADE
);

-- One domain per owner and name. It takes the id of one of its shelves (the ready
-- one if there is one), which also keeps the creation time inside the UUIDv7.
INSERT INTO "custom_domain" (id, user_id, name, state, reason, message, records, updated_at)
SELECT DISTINCT ON (user_id, domain) id, user_id, domain, domain_state, domain_reason, domain_message, domain_records, domain_updated_at
FROM "shelf"
WHERE domain IS NOT NULL
ORDER BY user_id, domain, (domain_state = 'ready') DESC, id;

ALTER TABLE "shelf" ADD COLUMN domain_id CHAR(36) NULL;
ALTER TABLE "shelf" ADD CONSTRAINT fk_shelf_domain FOREIGN KEY (domain_id) REFERENCES "custom_domain"(id) ON DELETE SET NULL;

UPDATE "shelf" s SET domain_id = d.id FROM "custom_domain" d WHERE s.user_id = d.user_id AND s.domain = d.name;

ALTER TABLE "shelf" DROP CONSTRAINT IF EXISTS uq_shelf_user_path;

-- A shelf that had a domain stays on its root. Only one can: a second shelf of the
-- same owner on the same domain (possible with requireReady) gets a path there.
UPDATE "shelf" SET path = CASE WHEN id = domain_id THEN NULL ELSE 'shelf-' || RIGHT(TRIM(id), 12) END
WHERE domain_id IS NOT NULL;

DROP INDEX IF EXISTS uq_shelf_domain_ready;
DROP INDEX IF EXISTS idx_shelf_domain;
ALTER TABLE "shelf" DROP COLUMN domain, DROP COLUMN domain_state, DROP COLUMN domain_reason,
    DROP COLUMN domain_message, DROP COLUMN domain_records, DROP COLUMN domain_updated_at;

CREATE INDEX IF NOT EXISTS idx_custom_domain_name ON "custom_domain" (name);
CREATE UNIQUE INDEX IF NOT EXISTS uq_custom_domain_ready ON "custom_domain" (name) WHERE state = 'ready';
CREATE INDEX IF NOT EXISTS idx_shelf_domain_id ON "shelf" (domain_id);
-- Paths are unique per owner on the instance, and per domain on a domain, where
-- the empty path is the root.
CREATE UNIQUE INDEX IF NOT EXISTS uq_shelf_user_path ON "shelf" (user_id, path) WHERE domain_id IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_shelf_domain_path ON "shelf" (domain_id, LOWER(COALESCE(path, ''))) WHERE domain_id IS NOT NULL;
