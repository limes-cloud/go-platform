CREATE DATABASE IF NOT EXISTS `shortlink`
  DEFAULT CHARACTER SET utf8mb4
  COLLATE utf8mb4_unicode_ci;

USE `shortlink`;

CREATE TABLE IF NOT EXISTS `shortlink` (
  `id`          int unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `app`         varchar(64) NOT NULL COMMENT '后台归属应用',
  `code`        varchar(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL COMMENT '全局唯一短码，大小写敏感',
  `kind`        varchar(16) NOT NULL COMMENT 'redirect 或 html',
  `title`       varchar(255) NOT NULL DEFAULT '' COMMENT '后台列表标题',
  `remark`      varchar(512) NOT NULL DEFAULT '' COMMENT '备注',
  `content`     mediumtext NOT NULL COMMENT 'kind=redirect 时为绝对URL，kind=html 时为HTML文档或片段',
  `status`      tinyint unsigned NOT NULL DEFAULT 1 COMMENT '0=禁用，1=启用',
  `created_at`  bigint NOT NULL DEFAULT 0 COMMENT '创建时间，Unix秒',
  `updated_at`  bigint NOT NULL DEFAULT 0 COMMENT '更新时间，Unix秒',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_shortlink_code` (`code`),
  KEY `idx_shortlink_app_kind_status_updated` (`app`, `kind`, `status`, `updated_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='短链与HTML托管';

CREATE TABLE IF NOT EXISTS `linkvisit` (
  `id`          bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '访问记录ID',
  `link_id`     int unsigned NOT NULL COMMENT '短链ID',
  `app`         varchar(64) NOT NULL COMMENT '短链所属应用',
  `code`        varchar(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL COMMENT '访问短码',
  `kind`        varchar(16) NOT NULL COMMENT 'redirect 或 html',
  `ip`          varchar(45) NOT NULL DEFAULT '' COMMENT '客户端IP',
  `browser`     varchar(64) NOT NULL DEFAULT '' COMMENT '浏览器名称',
  `browser_version` varchar(64) NOT NULL DEFAULT '' COMMENT '浏览器版本',
  `os`          varchar(64) NOT NULL DEFAULT '' COMMENT '操作系统',
  `os_version`  varchar(64) NOT NULL DEFAULT '' COMMENT '操作系统版本',
  `device_type` varchar(32) NOT NULL DEFAULT '' COMMENT '设备类型：desktop/mobile/tablet/bot/unknown',
  `device_model` varchar(64) NOT NULL DEFAULT '' COMMENT '设备型号',
  `referer`     varchar(1024) NOT NULL DEFAULT '' COMMENT '来源页面',
  `visited_at`  bigint NOT NULL DEFAULT 0 COMMENT '访问时间，Unix秒',
  PRIMARY KEY (`id`),
  KEY `idx_link_visit_time` (`visited_at`),
  KEY `idx_link_visit_link_time` (`link_id`, `visited_at`),
  KEY `idx_link_visit_code_time` (`code`, `visited_at`),
  KEY `idx_link_visit_app_time` (`app`, `visited_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='短链访问记录';
