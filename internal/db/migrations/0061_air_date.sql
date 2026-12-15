-- Date-coded episodes ("Show - 2017-03-06 - Title") carry their air date (ADR 0084).
ALTER TABLE items ADD COLUMN air_date date;

-- A date inside a file name. A text that is not a real date gives NULL.
CREATE FUNCTION pg_temp.name_date(p text) RETURNS date LANGUAGE plpgsql AS $$
DECLARE m text[];
BEGIN
    m := regexp_match(p, '(?:^|[^0-9])((?:19|20)[0-9]{2})[-. ]([01][0-9])[-. ]([0-3][0-9])(?:$|[^0-9])');
    IF m IS NULL THEN RETURN NULL; END IF;
    RETURN make_date(m[1]::int, m[2]::int, m[3]::int);
EXCEPTION WHEN others THEN
    RETURN NULL;
END $$;

UPDATE items SET air_date = pg_temp.name_date(regexp_replace(path, '^.*/', ''))
WHERE kind = 'episode' AND index_number IS NULL AND path IS NOT NULL;

CREATE INDEX items_series_air ON items (series_id, parent_index_number, index_number, air_date);
