CREATE TABLE IF NOT EXISTS `ddd_projection_checkpoints` (
    `projection` VARCHAR(255) NOT NULL,
    `position` BIGINT NOT NULL DEFAULT 0,
    `lease_owner` VARCHAR(255) NOT NULL DEFAULT '',
    `lease_until` DATETIME(6) NULL,
    `updated_at` DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    PRIMARY KEY (`projection`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
