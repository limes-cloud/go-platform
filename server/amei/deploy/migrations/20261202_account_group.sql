CREATE TABLE IF NOT EXISTS `account_group` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `app` varchar(32) NOT NULL,
  `name` varchar(128) NOT NULL,
  `created_at` bigint NOT NULL,
  `updated_at` bigint NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_account_group_name` (`app`, `name`),
  KEY `idx_account_group_app` (`app`, `id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='账号分组';

CREATE TABLE IF NOT EXISTS `account_group_binding` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `app` varchar(32) NOT NULL,
  `account_id` bigint unsigned NOT NULL,
  `group_id` bigint unsigned NOT NULL,
  `created_at` bigint NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_account_group_binding` (`app`, `account_id`, `group_id`),
  KEY `idx_account_group_binding_account` (`account_id`),
  KEY `idx_account_group_binding_group_id` (`group_id`),
  KEY `idx_account_group_binding_group` (`app`, `group_id`, `account_id`),
  CONSTRAINT `fk_account_group_binding_account` FOREIGN KEY (`account_id`) REFERENCES `account` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_account_group_binding_group` FOREIGN KEY (`group_id`) REFERENCES `account_group` (`id`) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='账号分组绑定';
