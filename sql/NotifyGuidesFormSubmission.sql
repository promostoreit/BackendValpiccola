BEGIN;

DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_trigger WHERE tgname = 'notify_touristic_guide_submission') THEN
    DROP TRIGGER notify_touristic_guide_submission ON event;
  END IF;
END $$;

DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_proc WHERE proname = 'notify_touristic_guide_submission') THEN
    DROP FUNCTION notify_touristic_guide_submission();
  END IF;
END $$;

CREATE OR REPLACE FUNCTION notify_touristic_guide_submission() RETURNS trigger AS $$
DECLARE
  page VARCHAR;
  details VARCHAR;
BEGIN
  page := NEW.details->>'Page';
  details := NEW.details->>'Details';

  IF NEW.details->>'Event_name' = 'form_submission_touristic_guide' THEN
    PERFORM pg_notify('notify_touristic_guide_submission', row_to_json(NEW)::text);
  END IF;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER notify_touristic_guide_submission
AFTER INSERT ON event
FOR EACH ROW
EXECUTE PROCEDURE notify_touristic_guide_submission();

COMMIT;
