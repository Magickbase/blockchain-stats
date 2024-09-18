CREATE TABLE `btc_transactions` (
    `id` int NOT NULL AUTO_INCREMENT,
    `txid` varchar(255) COLLATE utf8mb4_general_ci NOT NULL,
    `hash` varchar(255) COLLATE utf8mb4_general_ci NOT NULL,
    `version` int NOT NULL,
    `size` int NOT NULL,
    `vsize` int NOT NULL,
    `weight` int NOT NULL,
    `locktime` int NOT NULL,
    `block_height` int NOT NULL,
    `index` int NOT NULL,
    `total_btc_amount` bigint NOT NULL,
    `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uniq_hash` (`hash`),
    UNIQUE KEY `uniq_txid` (`txid`),
    KEY `idx_block_height` (`block_height`)
) ENGINE=InnoDB AUTO_INCREMENT=232 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci