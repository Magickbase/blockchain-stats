CREATE TABLE `btc_miners` (
    `id` int not null auto_increment,
    `address` varchar(255) not null,
    `address_type` varchar(255) not null,
    `block_height` int not null,
    `rewards` bigint not null,
    `created_at` timestamp not null default current_timestamp,
    `updated_at` timestamp not null default current_timestamp on update current_timestamp,
    primary key(`id`)
)