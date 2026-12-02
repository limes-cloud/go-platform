CREATE TABLE IF NOT EXISTS `account` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `app` varchar(32) NOT NULL,
  `platform` varchar(32) NOT NULL,
  `user_id` varchar(128) NOT NULL,
  `name` varchar(128) NOT NULL DEFAULT '',
  `token` mediumtext NOT NULL,
  `status` smallint NOT NULL DEFAULT '0',
  `reason` varchar(512) DEFAULT NULL,
  `ext` mediumtext NOT NULL,
  `checked_at` bigint DEFAULT NULL,
  `created_at` bigint NOT NULL,
  `updated_at` bigint NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_account_user` (`app`, `platform`, `user_id`),
  KEY `idx_account_probe` (`app`, `status`, `checked_at`, `id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='外部账号';

CREATE TABLE IF NOT EXISTS `account_channel` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `app` varchar(32) NOT NULL,
  `account_id` bigint unsigned NOT NULL,
  `channel_code` varchar(32) NOT NULL,
  `channel_uid` varchar(128) NOT NULL DEFAULT '',
  `name` varchar(128) NOT NULL DEFAULT '',
  `status` smallint NOT NULL DEFAULT '0',
  `priority` int NOT NULL DEFAULT '0',
  `quota` bigint unsigned DEFAULT NULL,
  `used_quota` bigint unsigned NOT NULL DEFAULT '0',
  `reason` varchar(512) DEFAULT NULL,
  `ext` mediumtext NOT NULL,
  `checked_at` bigint DEFAULT NULL,
  `created_at` bigint NOT NULL,
  `updated_at` bigint NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_account_channel` (`account_id`, `channel_code`),
  KEY `idx_channel_account_status` (`app`, `channel_code`, `status`, `priority`, `id`),
  KEY `idx_account_channel_account` (`app`, `account_id`, `id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='账号渠道';

CREATE TABLE IF NOT EXISTS `content_category` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `app` varchar(32) NOT NULL,
  `name` varchar(128) NOT NULL,
  `created_at` bigint NOT NULL,
  `updated_at` bigint NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_content_category` (`app`, `name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='内容分类';

CREATE TABLE IF NOT EXISTS `content` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `app` varchar(32) NOT NULL,
  `category_id` bigint unsigned NOT NULL,
  `title` varchar(255) NOT NULL,
  `cover` varchar(1024) NOT NULL DEFAULT '',
  `text` mediumtext NOT NULL,
  `video` varchar(1024) NOT NULL DEFAULT '',
  `status` smallint NOT NULL DEFAULT '0',
  `created_at` bigint NOT NULL,
  `updated_at` bigint NOT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_content_status` (`app`, `status`, `id`),
  KEY `idx_content_category` (`app`, `category_id`, `status`, `id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='内容帖子';
