-- SEO 管理破坏性迁移：迁移旧首页 HTML，并清理应用内的推送记录。

SET NAMES utf8mb4;

DROP TABLE IF EXISTS `seo_page_push`;
DROP TABLE IF EXISTS `seo_page`;

CREATE TABLE `seo_page` (
  `id`         int unsigned NOT NULL AUTO_INCREMENT,
  `app`        varchar(64) NOT NULL COMMENT '应用标识',
  `uuid`       char(12) NOT NULL COMMENT '首页为 /，其他页面为 12 位 key',
  `kind`       varchar(16) NOT NULL COMMENT 'home / content',
  `title`      varchar(255) NOT NULL DEFAULT '',
  `priority`   smallint unsigned NOT NULL DEFAULT 50,
  `status`     tinyint unsigned NOT NULL DEFAULT 1,
  `source`     varchar(32) NOT NULL DEFAULT 'manual',
  `html`       mediumtext NOT NULL,
  `html_hash`  char(32) NOT NULL DEFAULT '',
  `created_at` bigint NOT NULL DEFAULT 0,
  `updated_at` bigint NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_app_uuid` (`app`, `uuid`),
  KEY `idx_app_kind_status_priority` (`app`, `kind`, `status`, `priority`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='SEO 托管页面';

CREATE TABLE `seo_page_push` (
  `id`              int unsigned NOT NULL AUTO_INCREMENT,
  `app`             varchar(64) NOT NULL,
  `uuid`            char(12) NOT NULL,
  `platform`        varchar(32) NOT NULL,
  `url`             varchar(512) NOT NULL,
  `status`          varchar(16) NOT NULL DEFAULT 'pending',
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

INSERT INTO `seo_page`
  (`app`, `uuid`, `kind`, `title`, `priority`, `status`, `source`, `html`, `html_hash`, `created_at`, `updated_at`)
SELECT
  `keyword`,
  '/',
  'home',
  COALESCE(
    NULLIF(JSON_UNQUOTE(JSON_EXTRACT(`setting`, '$.seo.homeTitle')), 'null'),
    NULLIF(`show_name`, ''),
    `name`
  ),
  100,
  IF(
    JSON_UNQUOTE(JSON_EXTRACT(`setting`, '$.seo.enabled')) = 'true'
      AND CHAR_LENGTH(JSON_UNQUOTE(JSON_EXTRACT(`setting`, '$.seo.homeHtml'))) > 0,
    1,
    0
  ),
  'app-setting-migration',
  JSON_UNQUOTE(JSON_EXTRACT(`setting`, '$.seo.homeHtml')),
  MD5(JSON_UNQUOTE(JSON_EXTRACT(`setting`, '$.seo.homeHtml'))),
  `created_at`,
  `updated_at`
FROM `app`
WHERE JSON_VALID(`setting`) = 1
  AND JSON_UNQUOTE(JSON_EXTRACT(`setting`, '$.seo.homeHtml')) IS NOT NULL
  AND JSON_UNQUOTE(JSON_EXTRACT(`setting`, '$.seo.homeHtml')) <> 'null'
  AND CHAR_LENGTH(JSON_UNQUOTE(JSON_EXTRACT(`setting`, '$.seo.homeHtml'))) > 0;

UPDATE `seo_page`
SET `kind` = 'content'
WHERE `kind` = 'home'
  AND `uuid` <> '/';

UPDATE `app`
SET `setting` = JSON_SET(
  JSON_REMOVE(
    `setting`,
    '$.seo.homeHtml',
    '$.seo.sitemapEnabled',
    '$.seoPush.platforms.baidu.push',
    '$.seoPush.platforms.baidu.config.site',
    '$.seoPush.platforms.sogou.push',
    '$.seoPush.platforms.so360.push',
    '$.seoPush.platforms.shenma.push',
    '$.seoPush.platforms.toutiao.push',
    '$.seoPush.platforms.bing.push',
    '$.seoPush.platforms.google.push'
  ),
  '$.seo.pathPrefix',
  COALESCE(
    NULLIF(JSON_UNQUOTE(JSON_EXTRACT(`setting`, '$.seo.pathPrefix')), 'null'),
    '/s'
  )
)
WHERE JSON_VALID(`setting`) = 1;
