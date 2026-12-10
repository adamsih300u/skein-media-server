-- Photos and bios for people (ADR 0053).

-- Where a bio came from, whether an admin wrote it, and the lookup state.
ALTER TABLE people
    ADD COLUMN bio_locked      boolean     NOT NULL DEFAULT false,
    ADD COLUMN bio_source_name text        NOT NULL DEFAULT '',
    ADD COLUMN bio_source_url  text        NOT NULL DEFAULT '',
    ADD COLUMN bio_licence     text        NOT NULL DEFAULT '',
    ADD COLUMN wiki_title      text        NOT NULL DEFAULT '',
    ADD COLUMN lookup_state    text        NOT NULL DEFAULT 'pending'
        CHECK (lookup_state IN ('pending', 'done', 'none')),
    ADD COLUMN looked_up_at    timestamptz;
CREATE INDEX people_lookup_pending ON people (lookup_state) WHERE lookup_state = 'pending';

-- An artist or author item can point at its person, so one page covers both.
ALTER TABLE items ADD COLUMN person_id uuid REFERENCES people (id) ON DELETE SET NULL;
CREATE INDEX items_person ON items (person_id) WHERE person_id IS NOT NULL;

-- Photos can come from the new sources.
ALTER TABLE person_images DROP CONSTRAINT person_images_source_check;
ALTER TABLE person_images ADD CONSTRAINT person_images_source_check
    CHECK (source IN ('local', 'tmdb', 'fanarttv', 'wikipedia', 'openlibrary'));
