CREATE TABLE `btc_vouts` (
    `id` int NOT NULL AUTO_INCREMENT,
    `value` bigint NOT NULL,
    `address` varchar(255) COLLATE utf8mb4_general_ci NOT NULL,
    `script_pub_key` text COLLATE utf8mb4_general_ci NOT NULL,
    `txid` varchar(255) COLLATE utf8mb4_general_ci NOT NULL,
    `index` int NOT NULL,
    `status` tinyint NOT NULL,
    `consumed_txid` varchar(255) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '',
    `consumed_index` int NOT NULL DEFAULT '0',
    `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    `is_coinbase` tinyint NOT NULL,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uniq_txid_index` (`txid`,`index`),
    KEY `idx_consumed_txid_consumed_index` (`consumed_txid`,`consumed_index`)
) ENGINE=InnoDB AUTO_INCREMENT=463 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci