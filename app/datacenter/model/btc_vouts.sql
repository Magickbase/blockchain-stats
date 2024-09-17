CREATE TABLE `btc_vouts` (
    `id` int not null auto_increment,
    `value` bigint not null,
    `address` varchar(255) not null,
    `script_pub_key` text not null,
    `txid` varchar(255) not null,
    `is_coinbase` tinyint not null,
    `index` int not null,
    `status` tinyint not null,
    `consumed_txid` varchar(255) not null default '',
    `consumed_index` int not null default 0,
    `created_at` timestamp not null default current_timestamp,
    `updated_at` timestamp not null default current_timestamp on update current_timestamp,
    unique key `uniq_txid_index` (`txid`,`index`),
    primary key(`id`)
);