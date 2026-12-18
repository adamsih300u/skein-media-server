-- A profile's source type and its Convert HDR switch (ADR 0088).
ALTER TABLE convert_profiles
    ADD COLUMN source text NOT NULL DEFAULT 'standard'
        CHECK (source IN ('standard', 'grain', 'animation')),
    ADD COLUMN hdr boolean NOT NULL DEFAULT false;

-- True when the first video stream, ignoring attached pictures, is PQ or HLG.
CREATE FUNCTION convert_video_hdr(streams jsonb) RETURNS boolean
LANGUAGE sql IMMUTABLE PARALLEL SAFE AS $$
    SELECT coalesce((
        SELECT s ->> 'colorTransfer' IN ('smpte2084', 'arib-std-b67')
        FROM jsonb_array_elements(streams) s
        WHERE s ->> 'type' = 'video' AND s ->> 'codec' NOT IN ('mjpeg', 'png')
        LIMIT 1), false)
$$;
