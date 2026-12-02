-- 在 manager 的 ns_manager_v2 数据库中配置 AMEI 应用和菜单。

SET @now = UNIX_TIMESTAMP();

INSERT INTO `app` (
  `group_id`,
  `type`,
  `logo`,
  `favicon`,
  `keyword`,
  `name`,
  `show_name`,
  `private`,
  `loginable`,
  `status`,
  `reason`,
  `description`,
  `comment`,
  `setting`,
  `created_at`,
  `updated_at`
) VALUES (
  1,
  'base',
  'a8ba7d3f1762de8b883830a1fd72553f.png',
  'd9a4ed0a1c55578e9b37699c891a0254.ico',
  'amei',
  '爱媒助手',
  '爱媒助手',
  0,
  1,
  1,
  '',
  '多渠道内容分发助手',
  'AMEI 内容分发管理',
  '{"jwt":{"expire":3600,"secret":"amei","renewal":3600},"web":{"copyright":"amei","watermark":"爱媒助手"},"modules":["resource","configure"],"tracker":{"enable":true}}',
  @now,
  @now
)
ON DUPLICATE KEY UPDATE
  `group_id` = VALUES(`group_id`),
  `type` = VALUES(`type`),
  `logo` = VALUES(`logo`),
  `favicon` = VALUES(`favicon`),
  `name` = VALUES(`name`),
  `show_name` = VALUES(`show_name`),
  `private` = VALUES(`private`),
  `loginable` = VALUES(`loginable`),
  `status` = VALUES(`status`),
  `reason` = VALUES(`reason`),
  `description` = VALUES(`description`),
  `comment` = VALUES(`comment`),
  `setting` = VALUES(`setting`),
  `updated_at` = VALUES(`updated_at`);

SET @amei_app_id = (
  SELECT `id` FROM `app` WHERE `keyword` = 'amei' LIMIT 1
);

INSERT INTO `authorize` (
  `app_id`,
  `user_id`,
  `denied`,
  `tokens`,
  `logged_at`,
  `expired_at`,
  `created_at`
)
SELECT
  @amei_app_id,
  1,
  0,
  NULL,
  NULL,
  NULL,
  @now
WHERE NOT EXISTS (
  SELECT 1
  FROM `authorize`
  WHERE `app_id` = @amei_app_id AND `user_id` = 1
);

SET @legacy_platform_menu = (
  SELECT `id` FROM `menu`
  WHERE `app` = 'amei' AND `keyword` = 'AmeiPlatform'
  LIMIT 1
);
DELETE FROM `menu`
WHERE `app` = 'amei' AND @legacy_platform_menu IS NOT NULL AND `parent_id` = @legacy_platform_menu;
DELETE FROM `menu`
WHERE `app` = 'amei' AND `keyword` = 'AmeiPlatform';

SET @legacy_account_platform_menu = (
  SELECT `id` FROM `menu`
  WHERE `app` = 'amei' AND `keyword` = 'AmeiAccountPlatform'
  LIMIT 1
);
DELETE FROM `menu`
WHERE `app` = 'amei' AND @legacy_account_platform_menu IS NOT NULL AND `parent_id` = @legacy_account_platform_menu;
DELETE FROM `menu`
WHERE `app` = 'amei' AND `keyword` = 'AmeiAccountPlatform';

INSERT INTO `menu` (
  `app`, `parent_id`, `title`, `type`, `keyword`, `icon`,
  `path`, `component`, `weight`, `is_hidden`, `is_cache`, `is_affix`,
  `created_at`, `updated_at`
) VALUES (
  'amei', 0, '账号管理', 'M', 'AmeiAccount', 'iconsys-user',
  '/amei/account', '/amei/account', 40, 0, 1, 1, @now, @now
)
ON DUPLICATE KEY UPDATE
  `parent_id` = VALUES(`parent_id`),
  `title` = VALUES(`title`),
  `icon` = VALUES(`icon`),
  `component` = VALUES(`component`),
  `weight` = VALUES(`weight`),
  `is_hidden` = VALUES(`is_hidden`),
  `is_cache` = VALUES(`is_cache`),
  `is_affix` = VALUES(`is_affix`),
  `updated_at` = VALUES(`updated_at`);

INSERT INTO `menu` (
  `app`, `parent_id`, `title`, `type`, `keyword`, `icon`,
  `path`, `component`, `weight`, `is_hidden`, `is_cache`, `is_affix`,
  `created_at`, `updated_at`
) VALUES (
  'amei', 0, '内容分类', 'M', 'AmeiContentCategory', 'iconsys-caidan1',
  '/amei/content-category', '/amei/content-category', 20, 0, 1, 1, @now, @now
)
ON DUPLICATE KEY UPDATE
  `parent_id` = VALUES(`parent_id`),
  `title` = VALUES(`title`),
  `icon` = VALUES(`icon`),
  `component` = VALUES(`component`),
  `weight` = VALUES(`weight`),
  `is_hidden` = VALUES(`is_hidden`),
  `is_cache` = VALUES(`is_cache`),
  `is_affix` = VALUES(`is_affix`),
  `updated_at` = VALUES(`updated_at`);

INSERT INTO `menu` (
  `app`, `parent_id`, `title`, `type`, `keyword`, `icon`,
  `path`, `component`, `weight`, `is_hidden`, `is_cache`, `is_affix`,
  `created_at`, `updated_at`
) VALUES (
  'amei', 0, '内容管理', 'M', 'AmeiContent', 'iconsys-shuben',
  '/amei/content', '/amei/content', 10, 0, 1, 1, @now, @now
)
ON DUPLICATE KEY UPDATE
  `parent_id` = VALUES(`parent_id`),
  `title` = VALUES(`title`),
  `icon` = VALUES(`icon`),
  `component` = VALUES(`component`),
  `weight` = VALUES(`weight`),
  `is_hidden` = VALUES(`is_hidden`),
  `is_cache` = VALUES(`is_cache`),
  `is_affix` = VALUES(`is_affix`),
  `updated_at` = VALUES(`updated_at`);

SET @menu_account = (SELECT `id` FROM `menu` WHERE `app` = 'amei' AND `keyword` = 'AmeiAccount');
SET @menu_content_category = (SELECT `id` FROM `menu` WHERE `app` = 'amei' AND `keyword` = 'AmeiContentCategory');
SET @menu_content = (SELECT `id` FROM `menu` WHERE `app` = 'amei' AND `keyword` = 'AmeiContent');

INSERT INTO `menu` (
  `app`, `parent_id`, `title`, `type`, `api`, `method`, `permission`,
  `weight`, `created_at`, `updated_at`
) VALUES
  ('amei', @menu_account, '查询账号', 'BA', '/amei/api/v1/account', 'GET', NULL, 0, @now, @now),
  ('amei', @menu_account, '查询账号列表', 'BA', '/amei/api/v1/accounts', 'GET', NULL, 0, @now, @now),
  ('amei', @menu_account, '新增账号', 'A', '/amei/api/v1/account', 'POST', 'amei:account:add', 0, @now, @now),
  ('amei', @menu_account, '修改账号', 'A', '/amei/api/v1/account', 'PUT', 'amei:account:update', 0, @now, @now),
  ('amei', @menu_account, '删除账号', 'A', '/amei/api/v1/account', 'DELETE', 'amei:account:delete', 0, @now, @now),
  ('amei', @menu_account, '检测账号', 'A', '/amei/api/v1/account/check', 'POST', 'amei:account:check', 0, @now, @now),
  ('amei', @menu_account, '创建账号扫码会话', 'BA', '/amei/api/v1/account/qr/session', 'POST', NULL, 0, @now, @now),
  ('amei', @menu_account, '查询账号扫码状态', 'BA', '/amei/api/v1/account/qr/session', 'GET', NULL, 0, @now, @now),
  ('amei', @menu_account, '查询已实现平台', 'BA', '/amei/api/v1/platforms', 'GET', NULL, 0, @now, @now),
  ('amei', @menu_account, '查询账号渠道', 'BA', '/amei/api/v1/account/channel', 'GET', NULL, 0, @now, @now),
  ('amei', @menu_account, '查询账号渠道列表', 'BA', '/amei/api/v1/account/channels', 'GET', NULL, 0, @now, @now),
  ('amei', @menu_account, '新增账号渠道', 'A', '/amei/api/v1/account/channel', 'POST', 'amei:account-channel:add', 0, @now, @now),
  ('amei', @menu_account, '修改账号渠道', 'A', '/amei/api/v1/account/channel', 'PUT', 'amei:account-channel:update', 0, @now, @now),
  ('amei', @menu_account, '删除账号渠道', 'A', '/amei/api/v1/account/channel', 'DELETE', 'amei:account-channel:delete', 0, @now, @now),

  ('amei', @menu_content_category, '查询内容分类', 'BA', '/amei/api/v1/content-category', 'GET', NULL, 0, @now, @now),
  ('amei', @menu_content_category, '查询内容分类列表', 'BA', '/amei/api/v1/content-categories', 'GET', NULL, 0, @now, @now),
  ('amei', @menu_content_category, '新增内容分类', 'A', '/amei/api/v1/content-category', 'POST', 'amei:content-category:add', 0, @now, @now),
  ('amei', @menu_content_category, '修改内容分类', 'A', '/amei/api/v1/content-category', 'PUT', 'amei:content-category:update', 0, @now, @now),
  ('amei', @menu_content_category, '删除内容分类', 'A', '/amei/api/v1/content-category', 'DELETE', 'amei:content-category:delete', 0, @now, @now),

  ('amei', @menu_content, '查询内容', 'BA', '/amei/api/v1/content', 'GET', NULL, 0, @now, @now),
  ('amei', @menu_content, '查询内容列表', 'BA', '/amei/api/v1/contents', 'GET', NULL, 0, @now, @now),
  ('amei', @menu_content, '新增内容', 'A', '/amei/api/v1/content', 'POST', 'amei:content:add', 0, @now, @now),
  ('amei', @menu_content, '修改内容', 'A', '/amei/api/v1/content', 'PUT', 'amei:content:update', 0, @now, @now),
  ('amei', @menu_content, '删除内容', 'A', '/amei/api/v1/content', 'DELETE', 'amei:content:delete', 0, @now, @now)
ON DUPLICATE KEY UPDATE
  `parent_id` = VALUES(`parent_id`),
  `title` = VALUES(`title`),
  `permission` = VALUES(`permission`),
  `updated_at` = VALUES(`updated_at`);
