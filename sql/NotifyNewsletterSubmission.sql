BEGIN;

DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_trigger WHERE tgname = 'notify_newsletter_submission') THEN
    DROP TRIGGER notify_newsletter_submission ON event;
  END IF;
END $$;

DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_proc WHERE proname = 'notify_newsletter_submission') THEN
    DROP FUNCTION notify_newsletter_submission();
  END IF;
END $$;

CREATE OR REPLACE FUNCTION notify_newsletter_submission() RETURNS trigger AS $$
DECLARE
  page VARCHAR;
  details VARCHAR;
BEGIN
  page := NEW.details->>'Page';
  details := NEW.details->>'Details';

  IF NEW.details->>'Event_name' = 'newsletter' THEN
    PERFORM pg_notify('notify_newsletter_submission', row_to_json(NEW)::text);
  END IF;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER notify_newsletter_submission
AFTER INSERT ON event
FOR EACH ROW
EXECUTE PROCEDURE notify_newsletter_submission();

COMMIT;
