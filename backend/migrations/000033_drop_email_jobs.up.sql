-- Welcome and provider onboarding emails are now scheduled by Plunk
-- workflows, so the in-database queue is no longer used.
DROP TABLE IF EXISTS email_jobs;
