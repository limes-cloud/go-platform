-- SEO 页面托管与推送记录

CREATE TABLE IF NOT EXISTS `seo_page` (
  `id`         int unsigned NOT NULL AUTO_INCREMENT,
  `app`        varchar(64) NOT NULL COMMENT '应用标识',
  `uuid`       char(12) NOT NULL COMMENT '首页为 /，其他页面为 12 位 key',
  `kind`       varchar(16) NOT NULL COMMENT 'home / content',
  `title`      varchar(255) NOT NULL DEFAULT '',
  `priority`   smallint unsigned NOT NULL DEFAULT 50,
  `status`     tinyint unsigned NOT NULL DEFAULT 1 COMMENT '0 禁用 1 启用',
  `source`     varchar(32) NOT NULL DEFAULT 'manual',
  `html`       mediumtext NOT NULL,
  `html_hash`  char(32) NOT NULL DEFAULT '',
  `created_at` bigint NOT NULL DEFAULT 0,
  `updated_at` bigint NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_app_uuid` (`app`, `uuid`),
  KEY `idx_app_kind_status_priority` (`app`, `kind`, `status`, `priority`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='SEO 托管页面';

CREATE TABLE IF NOT EXISTS `seo_page_push` (
  `id`              int unsigned NOT NULL AUTO_INCREMENT,
  `app`             varchar(64) NOT NULL,
  `uuid`            char(12) NOT NULL,
  `platform`        varchar(32) NOT NULL,
  `url`             varchar(512) NOT NULL,
  `status`          varchar(16) NOT NULL DEFAULT 'pending' COMMENT 'pending/success/failed/stale',
  `message`         varchar(512) NOT NULL DEFAULT '',
  `pushed_hash`     char(32) NOT NULL DEFAULT '',
  `attempts`        int unsigned NOT NULL DEFAULT 0,
  `last_attempt_at` bigint NOT NULL DEFAULT 0,
  `next_retry_at`   bigint NOT NULL DEFAULT 0,
  `last_success_at` bigint NOT NULL DEFAULT 0,
  `created_at`      bigint NOT NULL DEFAULT 0,
  `updated_at`      bigint NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_app_uuid_platform` (`app`, `uuid`, `platform`),
  KEY `idx_app_platform_status` (`app`, `platform`, `status`),
  KEY `idx_platform_retry` (`platform`, `next_retry_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='SEO 页面推送状态';
