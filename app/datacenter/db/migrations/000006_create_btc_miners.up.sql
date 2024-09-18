CREATE TABLE `btc_miners` (
    `id` int NOT NULL AUTO_INCREMENT,
    `address` varchar(255) COLLATE utf8mb4_general_ci NOT NULL,
    `block_height` int NOT NULL,
    `rewards` bigint NOT NULL,
    `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    `address_type` varchar(255) COLLATE utf8mb4_general_ci NOT NULL,
    PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=232 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci