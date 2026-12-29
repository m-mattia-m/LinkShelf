-- Links become list items of one of three types: link, text or spacer.
ALTER TABLE `link`
    ADD COLUMN type VARCHAR(10) NOT NULL DEFAULT 'link',
    ADD COLUMN content VARCHAR(2000) NOT NULL DEFAULT '',
    ADD COLUMN spacer_config VARCHAR(500) NOT NULL DEFAULT '';

-- social_links holds a JSON object of platform to URL, "" when none is set.
ALTER TABLE `shelf`
    ADD COLUMN social_links VARCHAR(4000) NOT NULL DEFAULT '',
    ADD COLUMN social_in_header BOOLEAN NOT NULL DEFAULT true,
    ADD COLUMN social_in_footer BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN favicon_file VARCHAR(255) NOT NULL DEFAULT '',
    ADD COLUMN logo_file VARCHAR(255) NOT NULL DEFAULT '';
