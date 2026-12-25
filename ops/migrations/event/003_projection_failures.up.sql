CREATE TABLE IF NOT EXISTS `ddd_projection_failures` (
    `projection` VARCHAR(255) NOT NULL,
    `position` BIGINT NOT NULL,
    `event_id` CHAR(36) NOT NULL,
    `attempts` INT NOT NULL DEFAULT 0,
    `error` TEXT NOT NULL,
    `failed_at` DATETIME(6) NOT NULL,
    PRIMARY KEY (`projection`, `position`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
