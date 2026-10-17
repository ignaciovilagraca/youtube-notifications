CREATE TABLE `video`
(
    `id`          varchar(150) DEFAULT NULL,
    `title`       varchar(255) DEFAULT NULL,
    `channel_id`  varchar(255) DEFAULT NULL,
    `publishedAt` datetime     DEFAULT NULL,
    UNIQUE KEY `id` (`id`)
);