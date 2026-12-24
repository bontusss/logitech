-- Partnership enquiries from the public partnerships page. Admins review
-- them in the admin dashboard and move them through new -> in_review -> closed.
CREATE TABLE partnership_enquiries (
  id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  organisation_name  text NOT NULL CHECK (length(btrim(organisation_name)) BETWEEN 2 AND 160),
  contact_name       text NOT NULL CHECK (length(btrim(contact_name)) BETWEEN 2 AND 120),
  business_email     citext NOT NULL,
  phone              text NOT NULL,
  organisation_type  text NOT NULL CHECK (organisation_type IN (
                       'company', 'association', 'government', 'ngo',
                       'education', 'media', 'technology', 'other'
                     )),
  website            text,
  partnership_category text NOT NULL CHECK (partnership_category IN (
                       'ecommerce_retail', 'business_associations', 'logistics_infrastructure',
                       'financial_insurance', 'technology', 'institutional', 'media_marketing'
                     )),
  message            text NOT NULL CHECK (length(btrim(message)) BETWEEN 20 AND 3000),
  status             text NOT NULL DEFAULT 'new' CHECK (status IN ('new', 'in_review', 'closed')),
  admin_note         text NOT NULL DEFAULT '',
  ip                 text NOT NULL DEFAULT '',
  user_agent         text NOT NULL DEFAULT '',
  created_at         timestamptz NOT NULL DEFAULT now(),
  updated_at         timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX partnership_enquiries_status_idx ON partnership_enquiries (status, created_at DESC);
CREATE INDEX partnership_enquiries_created_idx ON partnership_enquiries (created_at DESC);

CREATE TRIGGER partnership_enquiries_set_updated_at
BEFORE UPDATE ON partnership_enquiries
FOR EACH ROW EXECUTE FUNCTION set_updated_at();
