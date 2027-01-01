-- Visits and link clicks, only written while analytics.internal is on. Single events
-- are deleted after analytics.retention.rawDays, the daily totals are kept longer.
CREATE TABLE IF NOT EXISTS `analytics_event` (
    id CHAR(36) NOT NULL,
    shelf_id CHAR(36) NOT NULL,
    link_id VARCHAR(36) NOT NULL DEFAULT '',
    kind VARCHAR(8) NOT NULL,
    session_id CHAR(32) NOT NULL,
    referrer VARCHAR(255) NOT NULL DEFAULT '',
    country VARCHAR(2) NOT NULL DEFAULT '',
    day CHAR(10) NOT NULL,
    created_at BIGINT NOT NULL,
    CONSTRAINT pk_analytics_event PRIMARY KEY (id),
    CONSTRAINT fk_analytics_event_shelf FOREIGN KEY (shelf_id) REFERENCES `shelf`(id) ON DELETE CASCADE
);
CREATE INDEX idx_analytics_event_shelf_day ON `analytics_event` (shelf_id, day, created_at);
CREATE INDEX idx_analytics_event_day ON `analytics_event` (day);

CREATE TABLE IF NOT EXISTS `analytics_daily` (
    shelf_id CHAR(36) NOT NULL,
    day CHAR(10) NOT NULL,
    kind VARCHAR(8) NOT NULL,
    item VARCHAR(255) NOT NULL DEFAULT '',
    total BIGINT NOT NULL,
    CONSTRAINT pk_analytics_daily PRIMARY KEY (shelf_id, day, kind, item),
    CONSTRAINT fk_analytics_daily_shelf FOREIGN KEY (shelf_id) REFERENCES `shelf`(id) ON DELETE CASCADE
);
CREATE INDEX idx_analytics_daily_day ON `analytics_daily` (day);

-- The salt of the anonymous session ids, shared by all replicas. Only today's is kept.
CREATE TABLE IF NOT EXISTS `analytics_salt` (
    day CHAR(10) NOT NULL,
    salt CHAR(64) NOT NULL,
    CONSTRAINT pk_analytics_salt PRIMARY KEY (day)
);
