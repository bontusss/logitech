CREATE TABLE billing_plans (
  id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  code              text NOT NULL UNIQUE,
  audience          text NOT NULL CHECK (audience IN ('customer', 'provider')),
  name              text NOT NULL,
  description       text NOT NULL DEFAULT '',
  price_amount      numeric(12, 2) NOT NULL DEFAULT 0 CHECK (price_amount >= 0),
  currency          char(3) NOT NULL DEFAULT 'NGN',
  billing_interval  text NOT NULL DEFAULT 'month'
                    CHECK (billing_interval IN ('month', 'year')),
  interval_count    smallint NOT NULL DEFAULT 1 CHECK (interval_count > 0),
  trial_days        smallint NOT NULL DEFAULT 0 CHECK (trial_days >= 0),
  features          jsonb NOT NULL DEFAULT '[]'::jsonb,
  entitlements      jsonb NOT NULL DEFAULT '{}'::jsonb,
  bachs_product_id  text,
  is_free           boolean NOT NULL DEFAULT false,
  is_active         boolean NOT NULL DEFAULT true,
  sort_order        integer NOT NULL DEFAULT 0,
  created_at        timestamptz NOT NULL DEFAULT now(),
  updated_at        timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX billing_plans_audience_idx
  ON billing_plans (audience, is_active, sort_order);

CREATE TRIGGER billing_plans_set_updated_at
BEFORE UPDATE ON billing_plans
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE billing_subscriptions (
  id                      uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  company_id              uuid REFERENCES companies (id) ON DELETE CASCADE,
  user_id                 uuid REFERENCES users (id) ON DELETE CASCADE,
  plan_id                 uuid NOT NULL REFERENCES billing_plans (id),
  pending_plan_id         uuid REFERENCES billing_plans (id),
  status                  text NOT NULL DEFAULT 'active'
                          CHECK (status IN ('trialing', 'active', 'past_due', 'unpaid', 'canceled', 'expired')),
  provider                text NOT NULL DEFAULT 'bachs',
  provider_customer_id    text,
  provider_subscription_id text UNIQUE,
  currency                char(3) NOT NULL DEFAULT 'NGN',
  amount                  numeric(12, 2) NOT NULL DEFAULT 0,
  current_period_start    timestamptz,
  current_period_end      timestamptz,
  next_billed_at          timestamptz,
  cancel_at_period_end    boolean NOT NULL DEFAULT false,
  canceled_at             timestamptz,
  trial_end               timestamptz,
  grace_until             timestamptz,
  provider_event_at       timestamptz,
  metadata                jsonb NOT NULL DEFAULT '{}'::jsonb,
  created_at              timestamptz NOT NULL DEFAULT now(),
  updated_at              timestamptz NOT NULL DEFAULT now(),
  CHECK ((company_id IS NULL) <> (user_id IS NULL))
);

CREATE UNIQUE INDEX billing_subscriptions_company_unique
  ON billing_subscriptions (company_id) WHERE company_id IS NOT NULL;
CREATE UNIQUE INDEX billing_subscriptions_user_unique
  ON billing_subscriptions (user_id) WHERE user_id IS NOT NULL;
CREATE INDEX billing_subscriptions_status_idx
  ON billing_subscriptions (status, next_billed_at);

CREATE TRIGGER billing_subscriptions_set_updated_at
BEFORE UPDATE ON billing_subscriptions
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE billing_checkout_sessions (
  id                    uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  company_id            uuid REFERENCES companies (id) ON DELETE CASCADE,
  user_id               uuid REFERENCES users (id) ON DELETE CASCADE,
  plan_id               uuid NOT NULL REFERENCES billing_plans (id),
  provider_checkout_id  text UNIQUE,
  checkout_url          text,
  status                text NOT NULL DEFAULT 'pending'
                        CHECK (status IN ('pending', 'completed', 'expired', 'failed')),
  amount                numeric(12, 2) NOT NULL DEFAULT 0,
  currency              char(3) NOT NULL DEFAULT 'NGN',
  discount_id           uuid,
  created_by            uuid REFERENCES users (id) ON DELETE SET NULL,
  metadata              jsonb NOT NULL DEFAULT '{}'::jsonb,
  created_at            timestamptz NOT NULL DEFAULT now(),
  completed_at          timestamptz,
  CHECK ((company_id IS NULL) <> (user_id IS NULL))
);

CREATE INDEX billing_checkout_sessions_owner_idx
  ON billing_checkout_sessions (company_id, user_id, created_at DESC);

CREATE TABLE billing_invoices (
  id                    uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  company_id            uuid REFERENCES companies (id) ON DELETE CASCADE,
  user_id               uuid REFERENCES users (id) ON DELETE CASCADE,
  subscription_id       uuid REFERENCES billing_subscriptions (id) ON DELETE SET NULL,
  provider_invoice_id   text UNIQUE,
  provider_charge_id    text,
  amount                numeric(12, 2) NOT NULL DEFAULT 0,
  amount_paid           numeric(12, 2) NOT NULL DEFAULT 0,
  currency              char(3) NOT NULL DEFAULT 'NGN',
  status                text NOT NULL DEFAULT 'open'
                        CHECK (status IN ('draft', 'open', 'paid', 'failed', 'uncollectible', 'void', 'refunded')),
  period_start          timestamptz,
  period_end            timestamptz,
  next_payment_attempt  timestamptz,
  attempt_count         smallint NOT NULL DEFAULT 0,
  paid_at               timestamptz,
  metadata              jsonb NOT NULL DEFAULT '{}'::jsonb,
  created_at            timestamptz NOT NULL DEFAULT now(),
  updated_at            timestamptz NOT NULL DEFAULT now(),
  CHECK ((company_id IS NULL) <> (user_id IS NULL))
);

CREATE INDEX billing_invoices_owner_idx
  ON billing_invoices (company_id, user_id, created_at DESC);

CREATE TRIGGER billing_invoices_set_updated_at
BEFORE UPDATE ON billing_invoices
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE billing_webhook_events (
  event_id          text PRIMARY KEY,
  event_type        text NOT NULL,
  provider_created_at timestamptz,
  payload           jsonb NOT NULL,
  status            text NOT NULL DEFAULT 'processing'
                    CHECK (status IN ('processing', 'processed', 'failed')),
  attempts          smallint NOT NULL DEFAULT 1,
  error             text,
  received_at       timestamptz NOT NULL DEFAULT now(),
  processed_at      timestamptz
);

CREATE TABLE billing_notifications (
  id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  subscription_id uuid NOT NULL REFERENCES billing_subscriptions (id) ON DELETE CASCADE,
  kind            text NOT NULL,
  period_end      timestamptz,
  sent_at         timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX billing_notifications_once_unique
  ON billing_notifications (subscription_id, kind, COALESCE(period_end, 'epoch'::timestamptz));

CREATE TABLE billing_discounts (
  id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  code              text NOT NULL UNIQUE,
  description       text NOT NULL DEFAULT '',
  percent_off       numeric(5, 2) CHECK (percent_off IS NULL OR (percent_off > 0 AND percent_off <= 100)),
  amount_off        numeric(12, 2) CHECK (amount_off IS NULL OR amount_off > 0),
  currency          char(3) NOT NULL DEFAULT 'NGN',
  audience          text CHECK (audience IN ('customer', 'provider')),
  max_redemptions   integer CHECK (max_redemptions IS NULL OR max_redemptions > 0),
  redemption_count  integer NOT NULL DEFAULT 0 CHECK (redemption_count >= 0),
  expires_at        timestamptz,
  is_active         boolean NOT NULL DEFAULT true,
  created_at        timestamptz NOT NULL DEFAULT now(),
  updated_at        timestamptz NOT NULL DEFAULT now(),
  CHECK (percent_off IS NOT NULL OR amount_off IS NOT NULL)
);

CREATE TRIGGER billing_discounts_set_updated_at
BEFORE UPDATE ON billing_discounts
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

INSERT INTO billing_plans
  (code, audience, name, description, price_amount, currency, features, entitlements, is_free, sort_order)
VALUES
  ('customer_free', 'customer', 'Free', 'For occasional senders who just need a reliable way to ship.', 0, 'NGN',
   '["Live rate comparison", "Booking and tracking", "Saved addresses", "Favourites and saved quotes", "WhatsApp quote sharing", "Receipts and payment records", "Standard support"]'::jsonb,
   '{"max_members":1,"recurring_shipments":false,"price_alerts":false,"delivery_windows":false,"self_service_changes":false,"insurance":false,"pod_archive_months":3,"bulk_booking":false,"spend_analytics":false,"branded_tracking":false,"monthly_invoicing":false,"api_access":false,"priority_support":false}'::jsonb,
   true, 10),
  ('customer_starter', 'customer', 'Starter', 'For regular shippers who want everyday shipments to run themselves.', 3500, 'NGN',
   '["Everything in Free", "Automatic recurring shipments", "Price watch and alerts", "Guaranteed delivery windows", "Self-service reschedule and cancel", "Extended proof-of-delivery archive", "Insurance add-on", "Priority support"]'::jsonb,
   '{"max_members":1,"recurring_shipments":true,"price_alerts":true,"delivery_windows":true,"self_service_changes":true,"insurance":true,"pod_archive_months":12,"bulk_booking":false,"spend_analytics":false,"branded_tracking":false,"monthly_invoicing":false,"api_access":false,"priority_support":true}'::jsonb,
   false, 20),
  ('customer_growth', 'customer', 'Growth', 'For online sellers and teams shipping every week.', 12000, 'NGN',
   '["Everything in Starter", "Team seats (5 included)", "Bulk booking and CSV upload", "Spend analytics and statements", "Branded tracking", "Monthly invoicing and credit terms", "Quarterly account review"]'::jsonb,
   '{"max_members":5,"recurring_shipments":true,"price_alerts":true,"delivery_windows":true,"self_service_changes":true,"insurance":true,"pod_archive_months":24,"bulk_booking":true,"spend_analytics":true,"branded_tracking":true,"monthly_invoicing":true,"api_access":false,"priority_support":true}'::jsonb,
   false, 30),
  ('customer_scale', 'customer', 'Scale', 'For high-volume shippers that need integrations and dedicated support.', 30000, 'NGN',
   '["Everything in Growth", "Unlimited team seats", "API and webhooks", "Custom integrations and onboarding", "Consolidated multi-entity billing", "Custom credit terms", "Dedicated account manager", "SLA and uptime commitments"]'::jsonb,
   '{"max_members":null,"recurring_shipments":true,"price_alerts":true,"delivery_windows":true,"self_service_changes":true,"insurance":true,"pod_archive_months":36,"bulk_booking":true,"spend_analytics":true,"branded_tracking":true,"monthly_invoicing":true,"api_access":true,"priority_support":true}'::jsonb,
   false, 40),
  ('provider_free', 'provider', 'Free', 'For independent operators getting their routes onto the marketplace.', 0, 'NGN',
   '["Verified company profile", "Public booking page", "One branch and 10 zone routes", "Up to two drivers", "Request inbox and delivery board", "Basic rate management", "Email support"]'::jsonb,
   '{"max_branches":1,"max_routes":10,"max_drivers":2,"max_staff":1,"confirmed_pricing":false,"payment_recording":false,"analytics":false,"roles":false,"promoted":false,"branded_tracking":false,"api_access":false,"custom_domain":false,"automation":false,"priority_support":false}'::jsonb,
   true, 10),
  ('provider_starter', 'provider', 'Starter', 'For small fleets taking regular bookings and adding branches.', 20000, 'NGN',
   '["Everything in Free", "Up to three branches and 30 zone routes", "Up to 10 drivers and three staff seats", "Confirmed pricing at acceptance", "Payment recording and receipts", "Standard support"]'::jsonb,
   '{"max_branches":3,"max_routes":30,"max_drivers":10,"max_staff":3,"confirmed_pricing":true,"payment_recording":true,"analytics":false,"roles":false,"promoted":false,"branded_tracking":false,"api_access":false,"custom_domain":false,"automation":false,"priority_support":false}'::jsonb,
   false, 20),
  ('provider_growth', 'provider', 'Growth', 'For growing multi-branch businesses that need control and visibility.', 35000, 'NGN',
   '["Everything in Starter", "Unlimited branches and routes", "Unlimited drivers and staff seats", "Roles and permissions", "Analytics and reports", "Finance reconciliation", "Promoted marketplace placement", "Branded notifications and tracking", "Priority support"]'::jsonb,
   '{"max_branches":null,"max_routes":null,"max_drivers":null,"max_staff":null,"confirmed_pricing":true,"payment_recording":true,"analytics":true,"roles":true,"promoted":true,"branded_tracking":true,"api_access":false,"custom_domain":false,"automation":false,"priority_support":true}'::jsonb,
   false, 30),
  ('provider_scale', 'provider', 'Scale', 'For established networks that need integrations, automation and an SLA.', 90000, 'NGN',
   '["Everything in Growth", "API, webhooks and store integrations", "Custom domain and white-label tracking", "Automated dispatch and route optimisation", "Branch-level rates and cut-offs", "Capacity forecasting", "Dedicated account manager and SLA", "Onboarding and data migration"]'::jsonb,
   '{"max_branches":null,"max_routes":null,"max_drivers":null,"max_staff":null,"confirmed_pricing":true,"payment_recording":true,"analytics":true,"roles":true,"promoted":true,"branded_tracking":true,"api_access":true,"custom_domain":true,"automation":true,"priority_support":true}'::jsonb,
   false, 40);
