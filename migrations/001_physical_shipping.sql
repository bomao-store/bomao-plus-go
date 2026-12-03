-- Physical-goods fulfilment (additive).
-- The Go service also applies these columns idempotently on startup.
ALTER TABLE sys_orders
  ADD COLUMN receiver_name VARCHAR(100) NULL,
  ADD COLUMN receiver_phone VARCHAR(30) NULL,
  ADD COLUMN receiver_address VARCHAR(500) NULL,
  ADD COLUMN shipping_company VARCHAR(100) NULL,
  ADD COLUMN tracking_number VARCHAR(100) NULL,
  ADD COLUMN shipped_time DATETIME NULL;
