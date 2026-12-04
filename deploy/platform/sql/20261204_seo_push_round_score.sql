-- SEO 推送轮次评分队列：按页面优先级和成功次数排序，支持百万级索引调度。

ALTER TABLE `seo_page_push`
  ADD COLUMN `success_count` bigint unsigned NOT NULL DEFAULT 0 COMMENT '当前内容版本成功推送次数' AFTER `pushed_hash`,
  ADD COLUMN `sort_score` int NOT NULL DEFAULT 0 COMMENT '调度分，priority - success_count * 101' AFTER `success_count`,
  ADD KEY `idx_push_queue` (`app`, `platform`, `sort_score`, `id`),
  ADD KEY `idx_push_success_time` (`app`, `platform`, `last_success_at`);

ALTER TABLE `seo_page`
  ADD KEY `idx_app_status_id` (`app`, `status`, `id`);

UPDATE `seo_page`
SET `priority` = 100
WHERE `priority` > 100;

CREATE TABLE `seo_push_bootstrap` (
  `id`              int unsigned NOT NULL AUTO_INCREMENT,
  `app`             varchar(64) NOT NULL,
  `platform`        varchar(32) NOT NULL,
  `cursor_id`       int unsigned NOT NULL DEFAULT 0,
  `status`          varchar(16) NOT NULL DEFAULT 'pending',
  `last_verified_at` bigint NOT NULL DEFAULT 0,
  `created_at`      bigint NOT NULL DEFAULT 0,
  `updated_at`      bigint NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_app_platform` (`app`, `platform`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='SEO 推送队列分批初始化进度';

UPDATE `seo_page_push` r
JOIN `seo_page` p
  ON p.app = r.app
 AND p.uuid = r.uuid
SET
  r.success_count = CASE
    WHEN r.status = 'success'
      AND r.pushed_hash <> ''
      AND r.pushed_hash = p.html_hash THEN 1
    ELSE 0
  END,
  r.sort_score = CAST(p.priority AS SIGNED) - CASE
    WHEN r.status = 'success'
      AND r.pushed_hash <> ''
      AND r.pushed_hash = p.html_hash THEN 101
    ELSE 0
  END,
  r.status = CASE
    WHEN r.status = 'success'
      AND (r.pushed_hash = '' OR r.pushed_hash <> p.html_hash) THEN 'stale'
    ELSE r.status
  END;

INSERT IGNORE INTO `seo_push_bootstrap`
  (`app`, `platform`, `cursor_id`, `status`,
   `last_verified_at`, `created_at`, `updated_at`)
SELECT
  a.keyword,
  platforms.platform,
  0,
  'pending',
  0,
  UNIX_TIMESTAMP(),
  UNIX_TIMESTAMP()
FROM `app` a
JOIN (
  SELECT 'baidu' AS platform
  UNION ALL SELECT 'sogou'
  UNION ALL SELECT 'shenma'
  UNION ALL SELECT 'bing'
) platforms
WHERE JSON_VALID(a.setting) = 1
  AND JSON_UNQUOTE(JSON_EXTRACT(
    a.setting,
    CONCAT('$.seoPush.platforms.', platforms.platform, '.autoPush')
  )) = 'true';
