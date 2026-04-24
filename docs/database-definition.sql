  -- MySQL 8.0.45 DDL — schema auto_shop_finder
  -- Maps AutoShopRemoteDTO / AutoShopDomainModel:
  --   auto_shop: name, image_url, rating, price_tier, latitude, longitude
  --   brand / category / payment_method: many-to-many via junction tables

  CREATE SCHEMA IF NOT EXISTS auto_shop_finder
    DEFAULT CHARACTER SET utf8mb4
    DEFAULT COLLATE utf8mb4_unicode_ci;

  USE auto_shop_finder;

  -- ---------------------------------------------------------------------------
  -- Reference entities (id + name from CategoryDomainModel, BrandDomainModel,
  -- PaymentMethodDomainModel)
  -- brand: vehicle manufacturers / makes — shared by auto_shop_brand (shop
  --   services this make) and vehicle.brand_id (user-registered vehicles).
  -- ---------------------------------------------------------------------------

  CREATE TABLE brand (
    id VARCHAR(64) NOT NULL,
    name VARCHAR(255) NOT NULL,
    PRIMARY KEY (id)
  ) ENGINE=InnoDB;

  CREATE TABLE category (
    id VARCHAR(64) NOT NULL,
    name VARCHAR(255) NOT NULL,
    PRIMARY KEY (id)
  ) ENGINE=InnoDB;

  CREATE TABLE payment_method (
    id VARCHAR(64) NOT NULL,
    name VARCHAR(255) NOT NULL,
    PRIMARY KEY (id)
  ) ENGINE=InnoDB;

  -- ---------------------------------------------------------------------------
  -- Auto shop (coordinates stored as columns; 1:1 with CoordinatesDomainModel)
  -- ---------------------------------------------------------------------------

  CREATE TABLE auto_shop (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    name VARCHAR(512) NOT NULL,
    image_url VARCHAR(2048) NOT NULL,
    rating FLOAT NOT NULL,
    price_tier INT NOT NULL,
    latitude DOUBLE NOT NULL,
    longitude DOUBLE NOT NULL,
    PRIMARY KEY (id),
    CONSTRAINT chk_auto_shop_rating CHECK (rating >= 0 AND rating <= 5),
    CONSTRAINT chk_auto_shop_price_tier CHECK (price_tier >= 0)
  ) ENGINE=InnoDB;

  -- ---------------------------------------------------------------------------
  -- Many-to-many: brands, categories, and payment methods per shop
  -- ---------------------------------------------------------------------------

  CREATE TABLE auto_shop_brand (
    auto_shop_id BIGINT UNSIGNED NOT NULL,
    brand_id VARCHAR(64) NOT NULL,
    PRIMARY KEY (auto_shop_id, brand_id),
    CONSTRAINT fk_auto_shop_brand_auto_shop
      FOREIGN KEY (auto_shop_id) REFERENCES auto_shop (id)
      ON DELETE CASCADE
      ON UPDATE CASCADE,
    CONSTRAINT fk_auto_shop_brand_brand
      FOREIGN KEY (brand_id) REFERENCES brand (id)
      ON DELETE RESTRICT
      ON UPDATE CASCADE
  ) ENGINE=InnoDB;

  CREATE TABLE auto_shop_category (
    auto_shop_id BIGINT UNSIGNED NOT NULL,
    category_id VARCHAR(64) NOT NULL,
    PRIMARY KEY (auto_shop_id, category_id),
    CONSTRAINT fk_auto_shop_category_auto_shop
      FOREIGN KEY (auto_shop_id) REFERENCES auto_shop (id)
      ON DELETE CASCADE
      ON UPDATE CASCADE,
    CONSTRAINT fk_auto_shop_category_category
      FOREIGN KEY (category_id) REFERENCES category (id)
      ON DELETE RESTRICT
      ON UPDATE CASCADE
  ) ENGINE=InnoDB;

  CREATE TABLE auto_shop_payment_method (
    auto_shop_id BIGINT UNSIGNED NOT NULL,
    payment_method_id VARCHAR(64) NOT NULL,
    PRIMARY KEY (auto_shop_id, payment_method_id),
    CONSTRAINT fk_auto_shop_payment_method_auto_shop
      FOREIGN KEY (auto_shop_id) REFERENCES auto_shop (id)
      ON DELETE CASCADE
      ON UPDATE CASCADE,
    CONSTRAINT fk_auto_shop_payment_method_payment_method
      FOREIGN KEY (payment_method_id) REFERENCES payment_method (id)
      ON DELETE RESTRICT
      ON UPDATE CASCADE
  ) ENGINE=InnoDB;

  -- ---------------------------------------------------------------------------
  -- AutoShopFinder users (OAuth), phone verification, vehicles, tow requests
  -- ---------------------------------------------------------------------------

  CREATE TABLE app_user (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    google_sub VARCHAR(255) NULL,
    apple_sub VARCHAR(255) NULL,
    `email` VARCHAR(255) NULL COMMENT 'Always normalized (e.g. LOWER(TRIM)) by application before INSERT/UPDATE; UNIQUE for merge-by-email linking.',
    display_name VARCHAR(255) NOT NULL,
    phone_e164 VARCHAR(32) NULL COMMENT 'E.164 format when set.',
    phone_verified_at DATETIME(6) NULL,
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    updated_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
    PRIMARY KEY (id),
    UNIQUE KEY uq_app_user_google_sub (google_sub),
    UNIQUE KEY uq_app_user_apple_sub (apple_sub),
    UNIQUE KEY uq_app_user_email (`email`),
    CONSTRAINT chk_app_user_oauth CHECK (google_sub IS NOT NULL OR apple_sub IS NOT NULL)
  ) ENGINE=InnoDB;

  CREATE TABLE phone_verification_challenge (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    user_id BIGINT UNSIGNED NOT NULL,
    phone_e164 VARCHAR(32) NOT NULL,
    otp_code_hash VARBINARY(64) NOT NULL,
    expires_at DATETIME(6) NOT NULL,
    consumed_at DATETIME(6) NULL,
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    PRIMARY KEY (id),
    KEY idx_phone_challenge_user_phone_exp (user_id, phone_e164, expires_at),
    CONSTRAINT fk_phone_challenge_user
      FOREIGN KEY (user_id) REFERENCES app_user (id)
      ON DELETE CASCADE
      ON UPDATE CASCADE
  ) ENGINE=InnoDB;

  CREATE TABLE vehicle (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    user_id BIGINT UNSIGNED NOT NULL,
    brand_id VARCHAR(64) NOT NULL,
    model_name VARCHAR(255) NOT NULL,
    model_year SMALLINT UNSIGNED NOT NULL,
    vehicle_type ENUM(
      'SEDAN',
      'HATCHBACK',
      'SUV',
      'PICK_UP_TRUCK',
      'CARGO_TRUCK',
      'SEMI_TRUCK'
    ) NOT NULL,
    license_plate VARCHAR(32) NOT NULL,
    vin VARCHAR(32) NULL,
    engine_serial VARCHAR(64) NULL,
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    deleted_at DATETIME(6) NULL,
    PRIMARY KEY (id),
    KEY idx_vehicle_user (user_id),
    CONSTRAINT chk_vehicle_model_year CHECK (model_year >= 1900 AND model_year <= 2100),
    CONSTRAINT fk_vehicle_user
      FOREIGN KEY (user_id) REFERENCES app_user (id)
      ON DELETE RESTRICT
      ON UPDATE CASCADE,
    CONSTRAINT fk_vehicle_brand
      FOREIGN KEY (brand_id) REFERENCES brand (id)
      ON DELETE RESTRICT
      ON UPDATE CASCADE
  ) ENGINE=InnoDB;

  CREATE TABLE vehicle_inspection (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    vehicle_id BIGINT UNSIGNED NOT NULL,
    issued_date DATE NOT NULL,
    expiration_date DATE NOT NULL,
    deleted_at DATETIME(6) NULL,
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    PRIMARY KEY (id),
    KEY idx_vehicle_inspection_vehicle (vehicle_id),
    CONSTRAINT chk_vehicle_inspection_dates CHECK (expiration_date >= issued_date),
    CONSTRAINT fk_vehicle_inspection_vehicle
      FOREIGN KEY (vehicle_id) REFERENCES vehicle (id)
      ON DELETE RESTRICT
      ON UPDATE CASCADE
  ) ENGINE=InnoDB;

  CREATE TABLE vehicle_inspection_annex (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    inspection_id BIGINT UNSIGNED NOT NULL,
    mime_type VARCHAR(64) NOT NULL,
    content LONGBLOB NOT NULL,
    original_filename VARCHAR(512) NULL,
    deleted_at DATETIME(6) NULL,
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    PRIMARY KEY (id),
    KEY idx_inspection_annex_inspection (inspection_id),
    CONSTRAINT chk_inspection_annex_mime CHECK (
      mime_type IN ('application/pdf', 'image/jpeg', 'image/png', 'image/bmp')
    ),
    CONSTRAINT fk_inspection_annex_inspection
      FOREIGN KEY (inspection_id) REFERENCES vehicle_inspection (id)
      ON DELETE RESTRICT
      ON UPDATE CASCADE
  ) ENGINE=InnoDB;

  CREATE TABLE vehicle_insurance (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    vehicle_id BIGINT UNSIGNED NOT NULL,
    issued_date DATE NOT NULL,
    validity_start DATE NOT NULL,
    expiration_date DATE NOT NULL,
    policy_id VARCHAR(128) NULL,
    deleted_at DATETIME(6) NULL,
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    PRIMARY KEY (id),
    KEY idx_vehicle_insurance_vehicle (vehicle_id),
    CONSTRAINT chk_vehicle_insurance_dates CHECK (
      expiration_date >= issued_date
      AND expiration_date >= validity_start
    ),
    CONSTRAINT fk_vehicle_insurance_vehicle
      FOREIGN KEY (vehicle_id) REFERENCES vehicle (id)
      ON DELETE RESTRICT
      ON UPDATE CASCADE
  ) ENGINE=InnoDB;

  CREATE TABLE vehicle_insurance_annex (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    insurance_id BIGINT UNSIGNED NOT NULL,
    mime_type VARCHAR(64) NOT NULL,
    content LONGBLOB NOT NULL,
    original_filename VARCHAR(512) NULL,
    deleted_at DATETIME(6) NULL,
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    PRIMARY KEY (id),
    KEY idx_insurance_annex_insurance (insurance_id),
    CONSTRAINT chk_insurance_annex_mime CHECK (
      mime_type IN ('application/pdf', 'image/jpeg', 'image/png', 'image/bmp')
    ),
    CONSTRAINT fk_insurance_annex_insurance
      FOREIGN KEY (insurance_id) REFERENCES vehicle_insurance (id)
      ON DELETE RESTRICT
      ON UPDATE CASCADE
  ) ENGINE=InnoDB;

  CREATE TABLE tow_truck_driver (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    display_name VARCHAR(255) NOT NULL,
    phone_e164 VARCHAR(32) NOT NULL,
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    PRIMARY KEY (id)
  ) ENGINE=InnoDB;

  CREATE TABLE tow_truck_request (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    user_id BIGINT UNSIGNED NOT NULL,
    vehicle_id BIGINT UNSIGNED NOT NULL,
    snapshot_brand_id VARCHAR(64) NULL,
    snapshot_brand_name VARCHAR(255) NOT NULL,
    snapshot_model_name VARCHAR(255) NOT NULL,
    snapshot_model_year SMALLINT UNSIGNED NOT NULL,
    snapshot_vehicle_type ENUM(
      'SEDAN',
      'HATCHBACK',
      'SUV',
      'PICK_UP_TRUCK',
      'CARGO_TRUCK',
      'SEMI_TRUCK'
    ) NOT NULL,
    snapshot_license_plate VARCHAR(32) NOT NULL,
    snapshot_vin VARCHAR(32) NULL,
    pickup_latitude DOUBLE NOT NULL,
    pickup_longitude DOUBLE NOT NULL,
    request_phone_e164 VARCHAR(32) NOT NULL,
    status ENUM('OPEN', 'ACCEPTED', 'COMPLETED', 'CANCELLED') NOT NULL DEFAULT 'OPEN',
    accepted_at DATETIME(6) NULL,
    accepted_by_driver_id BIGINT UNSIGNED NULL,
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    updated_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
    PRIMARY KEY (id),
    KEY idx_tow_request_status_created (status, created_at),
    KEY idx_tow_request_driver (accepted_by_driver_id),
    CONSTRAINT chk_tow_request_snapshot_year CHECK (
      snapshot_model_year >= 1900 AND snapshot_model_year <= 2100
    ),
    -- MySQL rejects CHECK on accepted_by_driver_id when the same column has an FK
    -- (Error 3823). Enforce: status=ACCEPTED => accepted_at and accepted_by_driver_id set, in application.
    CONSTRAINT fk_tow_request_user
      FOREIGN KEY (user_id) REFERENCES app_user (id)
      ON DELETE RESTRICT
      ON UPDATE CASCADE,
    CONSTRAINT fk_tow_request_vehicle
      FOREIGN KEY (vehicle_id) REFERENCES vehicle (id)
      ON DELETE RESTRICT
      ON UPDATE CASCADE,
    CONSTRAINT fk_tow_request_snapshot_brand
      FOREIGN KEY (snapshot_brand_id) REFERENCES brand (id)
      ON DELETE SET NULL
      ON UPDATE CASCADE,
    CONSTRAINT fk_tow_request_driver
      FOREIGN KEY (accepted_by_driver_id) REFERENCES tow_truck_driver (id)
      ON DELETE SET NULL
      ON UPDATE CASCADE
  ) ENGINE=InnoDB;
