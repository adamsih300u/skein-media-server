-- A profile converts only files whose video codec is listed (ADR 0081).
-- Empty means any codec.
ALTER TABLE convert_profiles ADD COLUMN source_codecs text[] NOT NULL DEFAULT '{}';

-- The first video stream's codec, ignoring attached pictures.
CREATE FUNCTION convert_video_codec(streams jsonb) RETURNS text
LANGUAGE sql IMMUTABLE PARALLEL SAFE AS $$
    SELECT s ->> 'codec' FROM jsonb_array_elements(streams) s
    WHERE s ->> 'type' = 'video' AND s ->> 'codec' NOT IN ('mjpeg', 'png')
    LIMIT 1
$$;
