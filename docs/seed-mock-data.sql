-- Identical data to seed-mock-data.sql; use this copy if the main file is locked in the IDE.
-- DELETE ... LIMIT satisfies MySQL Workbench safe updates (Error 1175) without key predicates.

USE auto_shop_finder;

SET FOREIGN_KEY_CHECKS = 0;
DELETE FROM vehicle_insurance_annex LIMIT 999999;
DELETE FROM vehicle_inspection_annex LIMIT 999999;
DELETE FROM vehicle_insurance LIMIT 999999;
DELETE FROM vehicle_inspection LIMIT 999999;
DELETE FROM tow_truck_request LIMIT 999999;
DELETE FROM vehicle LIMIT 999999;
DELETE FROM phone_verification_challenge LIMIT 999999;
DELETE FROM app_user LIMIT 999999;
DELETE FROM tow_truck_driver LIMIT 999999;
DELETE FROM auto_shop_payment_method LIMIT 999999;
DELETE FROM auto_shop_category LIMIT 999999;
DELETE FROM auto_shop_brand LIMIT 999999;
DELETE FROM auto_shop LIMIT 999999;
DELETE FROM brand LIMIT 999999;
DELETE FROM category LIMIT 999999;
DELETE FROM payment_method LIMIT 999999;
SET FOREIGN_KEY_CHECKS = 1;

-- ---------------------------------------------------------------------------
-- Reference data
-- ---------------------------------------------------------------------------

INSERT INTO brand (id, name) VALUES
  ('TOYOTA', 'Toyota'),
  ('FORD', 'Ford'),
  ('HONDA', 'Honda'),
  ('BMW', 'BMW'),
  ('MERCEDES', 'Mercedes-Benz'),
  ('GM', 'General Motors'),
  ('NISSAN', 'Nissan'),
  ('VOLKSWAGEN', 'Volkswagen'),
  ('HYUNDAI', 'Hyundai'),
  ('SUBARU', 'Subaru');

INSERT INTO category (id, name) VALUES
  ('BRAKES', 'Brakes'),
  ('ENGINE', 'Engine Repair'),
  ('OIL_TIRES', 'Oil & Tires'),
  ('TRANSMISSION', 'Transmission'),
  ('ELECTRICAL', 'Electrical'),
  ('AC_HEATING', 'AC & Heating'),
  ('BODYWORK', 'Bodywork'),
  ('INSPECTION', 'Inspection'),
  ('SUSPENSION', 'Suspension'),
  ('EXHAUST', 'Exhaust');

INSERT INTO payment_method (id, name) VALUES
  ('CASH', 'Cash'),
  ('CREDIT CARD', 'Credit Card'),
  ('DEBIT_CARD', 'Debit Card'),
  ('APPLE_PAY', 'Apple Pay'),
  ('BANK_TRANSFER', 'Bank Transfer'),
  ('CHECK', 'Check'),
  ('CRYPTO', 'Cryptocurrency');

-- ---------------------------------------------------------------------------
-- Auto shops (explicit ids for junction inserts)
-- ---------------------------------------------------------------------------

INSERT INTO auto_shop (id, name, image_url, rating, price_tier, latitude, longitude) VALUES
  (1, 'Test Auto Shop', 'https://i.pinimg.com/originals/87/fb/2c/87fb2c66c7fe36534ca19ad531f4fe76.png', 4.5, 3, 4.0, 72.0),
  (2, 'Downtown Brake Masters', 'https://i.pinimg.com/originals/87/fb/2c/87fb2c66c7fe36534ca19ad531f4fe76.png', 4.2, 2, 4.05, 72.08),
  (3, 'Elite Motors Garage', 'https://i.pinimg.com/originals/87/fb/2c/87fb2c66c7fe36534ca19ad531f4fe76.png', 4.8, 4, 4.12, 71.95),
  (4, 'Quick Lube Express', 'https://i.pinimg.com/originals/87/fb/2c/87fb2c66c7fe36534ca19ad531f4fe76.png', 3.9, 1, 3.98, 72.12),
  (5, 'Ford Certified Service Center', 'https://i.pinimg.com/originals/87/fb/2c/87fb2c66c7fe36534ca19ad531f4fe76.png', 4.6, 4, 4.02, 72.02),
  (6, 'Honda Pro Care', 'https://i.pinimg.com/originals/87/fb/2c/87fb2c66c7fe36534ca19ad531f4fe76.png', 4.4, 3, 4.15, 71.88),
  (7, 'Mercedes-Benz Star Service', 'https://i.pinimg.com/originals/87/fb/2c/87fb2c66c7fe36534ca19ad531f4fe76.png', 4.9, 5, 4.08, 72.15),
  (8, 'Budget Auto Fix', 'https://i.pinimg.com/originals/87/fb/2c/87fb2c66c7fe36534ca19ad531f4fe76.png', 3.5, 1, 3.92, 72.22),
  (9, 'Transmission Specialists LLC', 'https://i.pinimg.com/originals/87/fb/2c/87fb2c66c7fe36534ca19ad531f4fe76.png', 4.3, 3, 4.18, 71.92),
  (10, 'VW & Audi Workshop', 'https://i.pinimg.com/originals/87/fb/2c/87fb2c66c7fe36534ca19ad531f4fe76.png', 4.7, 4, 4.11, 72.05),
  (11, 'Hyundai City Service', 'https://i.pinimg.com/originals/87/fb/2c/87fb2c66c7fe36534ca19ad531f4fe76.png', 4.1, 2, 4.03, 71.98),
  (12, 'Subaru All-Wheel Drive Clinic', 'https://i.pinimg.com/originals/87/fb/2c/87fb2c66c7fe36534ca19ad531f4fe76.png', 4.5, 3, 4.07, 72.18),
  (13, 'GM Family Auto', 'https://i.pinimg.com/originals/87/fb/2c/87fb2c66c7fe36534ca19ad531f4fe76.png', 4.0, 2, 3.96, 72.01),
  (14, 'Independent Brakes & Tires', 'https://i.pinimg.com/originals/87/fb/2c/87fb2c66c7fe36534ca19ad531f4fe76.png', 4.6, 3, 4.14, 72.09),
  (15, 'Electric Avenue Diagnostics', 'https://i.pinimg.com/originals/87/fb/2c/87fb2c66c7fe36534ca19ad531f4fe76.png', 4.2, 4, 4.09, 71.85),
  (16, 'Cool Air AC Repair', 'https://i.pinimg.com/originals/87/fb/2c/87fb2c66c7fe36534ca19ad531f4fe76.png', 3.8, 2, 4.01, 72.25),
  (17, 'Paint & Dent Pro', 'https://i.pinimg.com/originals/87/fb/2c/87fb2c66c7fe36534ca19ad531f4fe76.png', 4.4, 4, 4.16, 71.90),
  (18, 'State Inspection Station 12', 'https://i.pinimg.com/originals/87/fb/2c/87fb2c66c7fe36534ca19ad531f4fe76.png', 4.0, 1, 3.99, 72.07),
  (19, 'Suspension Works', 'https://i.pinimg.com/originals/87/fb/2c/87fb2c66c7fe36534ca19ad531f4fe76.png', 4.5, 3, 4.13, 72.03),
  (20, 'Exhaust & Muffler King', 'https://i.pinimg.com/originals/87/fb/2c/87fb2c66c7fe36534ca19ad531f4fe76.png', 3.7, 2, 4.04, 71.96),
  (21, 'Multi-Brand Express', 'https://i.pinimg.com/originals/87/fb/2c/87fb2c66c7fe36534ca19ad531f4fe76.png', 4.3, 3, 4.06, 72.11),
  (22, 'Luxury Lane BMW', 'https://i.pinimg.com/originals/87/fb/2c/87fb2c66c7fe36534ca19ad531f4fe76.png', 4.9, 5, 4.17, 72.00),
  (23, 'Ford Truck Center', 'https://i.pinimg.com/originals/87/fb/2c/87fb2c66c7fe36534ca19ad531f4fe76.png', 4.5, 4, 4.10, 71.94),
  (24, 'Honda Hybrid Experts', 'https://i.pinimg.com/originals/87/fb/2c/87fb2c66c7fe36534ca19ad531f4fe76.png', 4.6, 4, 4.19, 72.14),
  (25, 'Nissan Leaf Service Point', 'https://i.pinimg.com/originals/87/fb/2c/87fb2c66c7fe36534ca19ad531f4fe76.png', 4.2, 3, 4.00, 72.06),
  (26, 'VW Classic Restoration', 'https://i.pinimg.com/originals/87/fb/2c/87fb2c66c7fe36534ca19ad531f4fe76.png', 4.8, 5, 4.05, 71.99),
  (27, 'Hyundai Warranty Hub', 'https://i.pinimg.com/originals/87/fb/2c/87fb2c66c7fe36534ca19ad531f4fe76.png', 4.4, 3, 4.12, 72.20),
  (28, 'Subaru Rally Tech', 'https://i.pinimg.com/originals/87/fb/2c/87fb2c66c7fe36534ca19ad531f4fe76.png', 4.7, 4, 4.08, 71.91),
  (29, 'GM Diesel Shop', 'https://i.pinimg.com/originals/87/fb/2c/87fb2c66c7fe36534ca19ad531f4fe76.png', 4.1, 3, 3.97, 72.16),
  (30, 'Corner Garage (No Brand)', 'https://i.pinimg.com/originals/87/fb/2c/87fb2c66c7fe36534ca19ad531f4fe76.png', 3.6, 1, 4.02, 72.04),
  (31, 'Premium Everything Auto', 'https://i.pinimg.com/originals/87/fb/2c/87fb2c66c7fe36534ca19ad531f4fe76.png', 4.8, 5, 4.20, 72.10),
  (32, 'Toyota Hybrid Service', 'https://i.pinimg.com/originals/87/fb/2c/87fb2c66c7fe36534ca19ad531f4fe76.png', 4.5, 4, 4.11, 71.87),
  (33, 'Budget Brakes Only', 'https://i.pinimg.com/originals/87/fb/2c/87fb2c66c7fe36534ca19ad531f4fe76.png', 3.4, 1, 3.95, 72.19),
  (34, 'Full Service Plaza', 'https://i.pinimg.com/originals/87/fb/2c/87fb2c66c7fe36534ca19ad531f4fe76.png', 4.3, 3, 4.09, 72.08),
  (35, 'Night Owl Auto 24h', 'https://i.pinimg.com/originals/87/fb/2c/87fb2c66c7fe36534ca19ad531f4fe76.png', 4.0, 2, 4.06, 72.13);

ALTER TABLE auto_shop AUTO_INCREMENT = 36;

INSERT INTO auto_shop_brand (auto_shop_id, brand_id) VALUES
  (2, 'TOYOTA'),
  (3, 'BMW'),
  (5, 'FORD'),
  (6, 'HONDA'),
  (7, 'MERCEDES'),
  (9, 'NISSAN'),
  (10, 'VOLKSWAGEN'),
  (11, 'HYUNDAI'),
  (12, 'SUBARU'),
  (13, 'GM'),
  (14, 'NISSAN'),
  (14, 'TOYOTA'),
  (19, 'TOYOTA'),
  (21, 'FORD'),
  (21, 'HONDA'),
  (21, 'TOYOTA'),
  (22, 'BMW'),
  (23, 'FORD'),
  (24, 'HONDA'),
  (25, 'NISSAN'),
  (26, 'VOLKSWAGEN'),
  (27, 'HYUNDAI'),
  (28, 'SUBARU'),
  (29, 'GM'),
  (31, 'MERCEDES'),
  (32, 'TOYOTA'),
  (34, 'FORD');

INSERT INTO auto_shop_category (auto_shop_id, category_id) VALUES
  (1, 'BRAKES'),
  (2, 'BRAKES'), (2, 'SUSPENSION'),
  (3, 'ENGINE'), (3, 'ELECTRICAL'),
  (4, 'OIL_TIRES'),
  (5, 'ENGINE'), (5, 'TRANSMISSION'),
  (6, 'BRAKES'), (6, 'OIL_TIRES'),
  (7, 'ENGINE'), (7, 'BODYWORK'), (7, 'ELECTRICAL'),
  (8, 'INSPECTION'),
  (9, 'TRANSMISSION'), (9, 'EXHAUST'),
  (10, 'ENGINE'), (10, 'ELECTRICAL'),
  (11, 'OIL_TIRES'), (11, 'AC_HEATING'),
  (12, 'SUSPENSION'), (12, 'BRAKES'),
  (13, 'ENGINE'), (13, 'OIL_TIRES'),
  (14, 'BRAKES'), (14, 'OIL_TIRES'), (14, 'SUSPENSION'),
  (15, 'ELECTRICAL'), (15, 'INSPECTION'),
  (16, 'AC_HEATING'),
  (17, 'BODYWORK'),
  (18, 'INSPECTION'), (18, 'BRAKES'),
  (19, 'SUSPENSION'),
  (20, 'EXHAUST'), (20, 'ENGINE'),
  (21, 'BRAKES'), (21, 'ENGINE'), (21, 'OIL_TIRES'),
  (22, 'ENGINE'), (22, 'ELECTRICAL'), (22, 'BODYWORK'),
  (23, 'ENGINE'), (23, 'TRANSMISSION'),
  (24, 'ELECTRICAL'), (24, 'ENGINE'),
  (25, 'ENGINE'), (25, 'OIL_TIRES'),
  (26, 'BODYWORK'), (26, 'ENGINE'),
  (27, 'OIL_TIRES'), (27, 'BRAKES'),
  (28, 'SUSPENSION'), (28, 'BRAKES'), (28, 'TRANSMISSION'),
  (29, 'ENGINE'), (29, 'EXHAUST'),
  (30, 'INSPECTION'),
  (31, 'ENGINE'), (31, 'BODYWORK'), (31, 'AC_HEATING'),
  (32, 'ENGINE'), (32, 'OIL_TIRES'),
  (33, 'BRAKES'),
  (34, 'BRAKES'), (34, 'ENGINE'), (34, 'TRANSMISSION'), (34, 'ELECTRICAL'),
  (35, 'OIL_TIRES'), (35, 'BRAKES');

INSERT INTO auto_shop_payment_method (auto_shop_id, payment_method_id) VALUES
  (1, 'CASH'), (1, 'CREDIT CARD'),
  (2, 'CASH'), (2, 'CREDIT CARD'), (2, 'DEBIT_CARD'),
  (3, 'CREDIT CARD'), (3, 'APPLE_PAY'), (3, 'BANK_TRANSFER'),
  (4, 'CASH'),
  (5, 'CASH'), (5, 'CREDIT CARD'), (5, 'CHECK'),
  (6, 'DEBIT_CARD'), (6, 'CREDIT CARD'),
  (7, 'CREDIT CARD'), (7, 'BANK_TRANSFER'), (7, 'APPLE_PAY'), (7, 'CHECK'),
  (8, 'CASH'), (8, 'CHECK'),
  (9, 'CASH'), (9, 'CREDIT CARD'), (9, 'DEBIT_CARD'),
  (10, 'CREDIT CARD'), (10, 'BANK_TRANSFER'),
  (11, 'CASH'), (11, 'DEBIT_CARD'), (11, 'APPLE_PAY'),
  (12, 'CASH'), (12, 'CREDIT CARD'),
  (13, 'CASH'), (13, 'CREDIT CARD'), (13, 'CHECK'),
  (14, 'CASH'), (14, 'CREDIT CARD'), (14, 'APPLE_PAY'),
  (15, 'CREDIT CARD'), (15, 'CRYPTO'),
  (16, 'CASH'), (16, 'DEBIT_CARD'),
  (17, 'CREDIT CARD'), (17, 'BANK_TRANSFER'), (17, 'CHECK'),
  (18, 'CASH'),
  (19, 'CASH'), (19, 'CREDIT CARD'),
  (20, 'CASH'), (20, 'CHECK'),
  (21, 'CASH'), (21, 'CREDIT CARD'), (21, 'DEBIT_CARD'), (21, 'APPLE_PAY'),
  (22, 'CREDIT CARD'), (22, 'BANK_TRANSFER'), (22, 'APPLE_PAY'),
  (23, 'CASH'), (23, 'CREDIT CARD'), (23, 'DEBIT_CARD'),
  (24, 'CREDIT CARD'), (24, 'APPLE_PAY'),
  (25, 'CASH'), (25, 'DEBIT_CARD'),
  (26, 'CREDIT CARD'), (26, 'BANK_TRANSFER'), (26, 'CHECK'),
  (27, 'CASH'), (27, 'CREDIT CARD'),
  (28, 'CASH'), (28, 'CREDIT CARD'), (28, 'DEBIT_CARD'), (28, 'CRYPTO'),
  (29, 'CASH'), (29, 'CHECK'),
  (30, 'CASH'),
  (31, 'CREDIT CARD'), (31, 'BANK_TRANSFER'), (31, 'APPLE_PAY'),
  (32, 'CASH'), (32, 'CREDIT CARD'),
  (33, 'CASH'),
  (34, 'CASH'), (34, 'CREDIT CARD'), (34, 'DEBIT_CARD'), (34, 'BANK_TRANSFER'),
  (35, 'CASH'), (35, 'CREDIT CARD'), (35, 'APPLE_PAY');

-- ---------------------------------------------------------------------------
-- AutoShopFinder: users, vehicles, inspection/insurance, tow (dev mock)
-- ---------------------------------------------------------------------------

INSERT INTO app_user (
  id,
  google_sub,
  apple_sub,
  `email`,
  display_name,
  phone_e164,
  phone_verified_at,
  created_at,
  updated_at
) VALUES
  (
    1,
    'google|mock_subject_alex',
    'apple|mock_subject_alex',
    'alex@example.com',
    'Alex Driver',
    '+15551230001',
    '2026-01-15 10:00:00.000000',
    '2026-01-10 08:00:00.000000',
    '2026-01-15 10:00:00.000000'
  ),
  (
    2,
    'google|mock_subject_carol',
    NULL,
    'carol@example.com',
    'Carol Commuter',
    NULL,
    NULL,
    '2026-01-12 09:00:00.000000',
    '2026-01-12 09:00:00.000000'
  );

INSERT INTO tow_truck_driver (id, display_name, phone_e164, created_at) VALUES
  (1, 'Pat TowPro', '+15559876543', '2026-01-01 00:00:00.000000');

INSERT INTO vehicle (
  id,
  user_id,
  brand_id,
  model_name,
  model_year,
  vehicle_type,
  license_plate,
  vin,
  engine_serial,
  created_at,
  deleted_at
) VALUES
  (
    1,
    1,
    'TOYOTA',
    'Camry',
    2022,
    'SEDAN',
    'ABC-1234',
    NULL,
    NULL,
    '2026-01-11 12:00:00.000000',
    NULL
  ),
  (
    2,
    2,
    'HONDA',
    'Civic',
    2019,
    'HATCHBACK',
    'XYZ-9876',
    '1HGBH41JXMN109186',
    NULL,
    '2026-01-13 14:00:00.000000',
    NULL
  );

INSERT INTO vehicle_inspection (
  id,
  vehicle_id,
  issued_date,
  expiration_date,
  deleted_at,
  created_at
) VALUES
  (1, 1, '2025-06-01', '2026-05-31', NULL, '2026-01-11 12:05:00.000000');

-- Minimal PDF header bytes for dev-only annex content (not a full valid file).
INSERT INTO vehicle_inspection_annex (
  id,
  inspection_id,
  mime_type,
  content,
  original_filename,
  deleted_at,
  created_at
) VALUES
  (
    1,
    1,
    'application/pdf',
    X'255044462D312E340A2520504446206D6F636B0A',
    'inspection-mock.pdf',
    NULL,
    '2026-01-11 12:06:00.000000'
  );

INSERT INTO vehicle_insurance (
  id,
  vehicle_id,
  issued_date,
  validity_start,
  expiration_date,
  policy_id,
  deleted_at,
  created_at
) VALUES
  (
    1,
    1,
    '2025-12-01',
    '2026-01-01',
    '2026-12-31',
    'POL-MOCK-001',
    NULL,
    '2026-01-11 12:07:00.000000'
  ),
  (
    2,
    1,
    '2024-01-01',
    '2024-01-01',
    '2024-12-31',
    'POL-OLD-RETIRED',
    '2026-01-11 12:08:00.000000',
    '2026-01-11 12:08:00.000000'
  );

INSERT INTO vehicle_insurance_annex (
  id,
  insurance_id,
  mime_type,
  content,
  original_filename,
  deleted_at,
  created_at
) VALUES
  (
    1,
    1,
    'image/png',
    X'89504E470D0A1A0A0000000D49484452',
    'insurance-card-mock.png',
    NULL,
    '2026-01-11 12:09:00.000000'
  );

INSERT INTO tow_truck_request (
  id,
  user_id,
  vehicle_id,
  snapshot_brand_id,
  snapshot_brand_name,
  snapshot_model_name,
  snapshot_model_year,
  snapshot_vehicle_type,
  snapshot_license_plate,
  snapshot_vin,
  pickup_latitude,
  pickup_longitude,
  request_phone_e164,
  status,
  accepted_at,
  accepted_by_driver_id,
  created_at,
  updated_at
) VALUES
  (
    1,
    1,
    1,
    'TOYOTA',
    'Toyota',
    'Camry',
    2022,
    'SEDAN',
    'ABC-1234',
    NULL,
    4.05,
    72.10,
    '+15551230001',
    'OPEN',
    NULL,
    NULL,
    '2026-01-20 16:00:00.000000',
    '2026-01-20 16:00:00.000000'
  ),
  (
    2,
    1,
    1,
    'TOYOTA',
    'Toyota',
    'Camry',
    2022,
    'SEDAN',
    'ABC-1234',
    NULL,
    4.06,
    72.11,
    '+15551230001',
    'ACCEPTED',
    '2026-01-20 17:30:00.000000',
    1,
    '2026-01-20 16:30:00.000000',
    '2026-01-20 17:30:00.000000'
  );

INSERT INTO phone_verification_challenge (
  id,
  user_id,
  phone_e164,
  otp_code_hash,
  expires_at,
  consumed_at,
  created_at
) VALUES
  (
    1,
    2,
    '+15557654321',
    UNHEX(REPEAT('AB', 32)),
    '2026-12-31 23:59:59.000000',
    NULL,
    '2026-01-14 11:00:00.000000'
  );

ALTER TABLE app_user AUTO_INCREMENT = 3;
ALTER TABLE tow_truck_driver AUTO_INCREMENT = 2;
ALTER TABLE vehicle AUTO_INCREMENT = 3;
ALTER TABLE vehicle_inspection AUTO_INCREMENT = 2;
ALTER TABLE vehicle_inspection_annex AUTO_INCREMENT = 2;
ALTER TABLE vehicle_insurance AUTO_INCREMENT = 3;
ALTER TABLE vehicle_insurance_annex AUTO_INCREMENT = 2;
ALTER TABLE tow_truck_request AUTO_INCREMENT = 3;
ALTER TABLE phone_verification_challenge AUTO_INCREMENT = 2;
