CREATE TABLE IF NOT EXISTS `sys_region` (
  `code` CHAR(6) NOT NULL,
  `parent_code` CHAR(6) NOT NULL DEFAULT '000000',
  `name` VARCHAR(64) NOT NULL,
  `level` TINYINT NOT NULL,
  `sort` INT NOT NULL DEFAULT 0,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`code`),
  KEY `idx_region_parent` (`parent_code`),
  KEY `idx_region_level` (`level`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
