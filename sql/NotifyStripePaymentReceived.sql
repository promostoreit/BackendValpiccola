BEGIN;

DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_trigger WHERE tgname = 'notify_stripe_payment_received') THEN
    DROP TRIGGER notify_stripe_payment_received ON stripe_payments;
  END IF;
END $$;

DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_proc WHERE proname = 'notify_stripe_payment_received') THEN
    DROP FUNCTION notify_stripe_payment_received();
  END IF;
END $$;

CREATE OR REPLACE FUNCTION notify_stripe_payment_received() RETURNS trigger AS $$
DECLARE
  data_to_send JSON;
BEGIN
  -- Create a JSON object with the specific columns, now including cart_session_id
  data_to_send := json_build_object(
    'product_id', NEW.product_id,
    'product_slug', NEW.product_slug,
    'product_type', NEW.product_type,
    'customer_email', NEW.customer_email,
    'origin', NEW.origin,
    'cart_session_id', NEW.cart_session_id
  );
  
  -- Use pg_notify to send the data, with channel name same as function name
  PERFORM pg_notify('notify_stripe_payment_received', data_to_send::text);
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER notify_stripe_payment_received
AFTER INSERT ON stripe_payments
FOR EACH ROW
EXECUTE PROCEDURE notify_stripe_payment_received();

COMMIT;
