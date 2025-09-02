-- =========================
-- Table: cities
-- =========================
CREATE TABLE cities (
    id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

-- =========================
-- Table: areas
-- =========================
CREATE TABLE areas (
    id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    city_id INT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    -- INDEX idx_city_id (city_id),
    -- CONSTRAINT fk_areas_city FOREIGN KEY (city_id) REFERENCES cities(id)
);

-- =========================
-- Table: sites
-- =========================
CREATE TABLE sites (
    id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(150) NOT NULL,
    width DECIMAL(10,2) NOT NULL,
    height DECIMAL(10,2) NOT NULL,
    location VARCHAR(255) NOT NULL,
    facing VARCHAR(50),
    type VARCHAR(50),
    traffic VARCHAR(100),
    area_id INT NOT NULL,
    city_id INT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    -- INDEX idx_area_id (area_id),
    -- INDEX idx_city_id (city_id),
    -- CONSTRAINT fk_sites_area FOREIGN KEY (area_id) REFERENCES areas(id),
    -- CONSTRAINT fk_sites_city FOREIGN KEY (city_id) REFERENCES cities(id)
);

-- =========================
-- Table: users
-- =========================
CREATE TABLE users (
    id INT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    username VARCHAR(100) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    first_name VARCHAR(100),
    last_name VARCHAR(100),
    mobile VARCHAR(20)NOT NULL UNIQUE,
    is_active TINYINT(1) DEFAULT 0,
    is_admin TINYINT(1) NOT NULL DEFAULT 0,
    cities JSON NOT NULL DEFAULT (JSON_ARRAY()),
    token VARCHAR(500) DEFAULT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

-- =========================
-- Table: upload_types
-- =========================
CREATE TABLE upload_types (
    id INT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE
);

-- =========================
-- Table: img_uploads
-- =========================
CREATE TABLE img_uploads (
    id INT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    upload_type_id INT UNSIGNED NOT NULL,
    city_id INT NOT NULL,
    area_id INT NOT NULL,
    site_id INT NOT NULL,
    img_url VARCHAR(255) NOT NULL,
    user_id INT UNSIGNED NOT NULL,
    latitude FLOAT(10, 6) NULL,  -- Latitude with 6 decimal places
    longitude FLOAT(10, 6) NULL, -- Longitude with 6 decimal places
    site_details VARCHAR(500) NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- =========================
-- Table: tasks
-- =========================
CREATE TABLE tasks (
    id INT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    title VARCHAR(150) NOT NULL,
    description TEXT,
    city_id INT NOT NULL,
    area_id INT NOT NULL,
    site_id INT NOT NULL,
    user_id INT UNSIGNED NOT NULL,
    status ENUM('pending','completed') NOT NULL DEFAULT 'pending',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    created_by INT UNSIGNED NOT NULL
);
