-- Metadata for every uploaded object. Object bytes live in Cloudflare R2; this
-- table is the source of truth for keys, ownership and visibility.
CREATE TABLE files (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  company_id     uuid REFERENCES companies(id) ON DELETE CASCADE,
  uploaded_by    uuid REFERENCES users(id) ON DELETE SET NULL,
  kind           text NOT NULL,
  object_key     text NOT NULL UNIQUE,
  original_name  text NOT NULL DEFAULT '',
  content_type   text NOT NULL,
  size_bytes     bigint NOT NULL DEFAULT 0,
  visibility     text NOT NULL CHECK (visibility IN ('public', 'private')),
  status         text NOT NULL DEFAULT 'pending'
                 CHECK (status IN ('pending', 'uploaded', 'deleted')),
  public_url     text,
  created_at     timestamptz NOT NULL DEFAULT now(),
  updated_at     timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX files_company_kind_idx ON files (company_id, kind, created_at DESC);
CREATE INDEX files_company_status_idx ON files (company_id, status);

-- Track the objects that back legacy URL columns so they can be migrated and
-- cleaned up without losing the original Cloudinary references.
ALTER TABLE files ADD COLUMN source_url text;
-- The same legacy URL can back more than one kind, so this index is not unique.
CREATE INDEX files_source_url_idx ON files (source_url) WHERE source_url IS NOT NULL;
