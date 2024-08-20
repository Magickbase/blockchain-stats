CREATE TABLE IF NOT EXISTS `ckb_udt_indicators`(
    `id` BIGINT NOT NULL AUTO_INCREMENT COMMENT 'id primary key',
    `type_hash` varchar(66) NOT NULL DEFAULT '' COMMENT 'udts type_hash',
    `timestamp` BIGINT NOT NULL DEFAULT 0 COMMENT 'indicators timestamp',
    `transactions_count` INTEGER NOT NULL DEFAULT 0 COMMENT 'daily total transactions count',
    `transactions_udt_amount` DECIMAL(40, 0) UNSIGNED NOT NULL DEFAULT 0 COMMENT 'daily total transactions udt_amount',
    `holders_count` INTEGER NOT NULL DEFAULT 0 COMMENT 'daily total holders count',
    `holders_percentage_distribution` JSON NOT NULL COMMENT 'daily top holders percentage distribution',
    `create_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT 'created time',
    `update_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT 'updated time',
    PRIMARY KEY(`id`),
    KEY `index_udt_type_hash_on_ckb_udt_indicators`(`type_hash`),
    UNIQUE KEY `uc_udt_id_and_timestamp_on_ckb_udt_indicators`(`type_hash`, `timestamp`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;