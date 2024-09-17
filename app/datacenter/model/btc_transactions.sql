CREATE TABLE `btc_transactions` (
    `id` int not null auto_increment,
    `txid` varchar(255) not null,
    `hash` varchar(255) not null,
    `version` int not null,
    `size` int not null,
    `vsize` int not null,
    `weight` int not null,
    `locktime` int not null,
    `block_height` int not null,
    `index` int not null,
    `total_btc_amount` bigint not null,
    `created_at` timestamp not null default current_timestamp,
    `updated_at` timestamp not null default current_timestamp on update current_timestamp,
    unique key `uniq_hash` (`hash`),
    unique key `uniq_txid` (`txid`),
    key `idx_block_height` (`block_height`),
    primary key(`id`)
);