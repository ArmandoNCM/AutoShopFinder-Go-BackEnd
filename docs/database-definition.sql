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
