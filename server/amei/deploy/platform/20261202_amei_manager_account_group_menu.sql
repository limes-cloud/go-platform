SET @menu_account = (
  SELECT `id`
  FROM `menu`
  WHERE `app` = 'amei' AND `keyword` = 'AmeiAccount'
);
SET @now = UNIX_TIMESTAMP();

INSERT INTO `menu` (
  `app`, `parent_id`, `title`, `type`, `api`, `method`, `permission`,
  `weight`, `created_at`, `updated_at`
) VALUES
  ('amei', @menu_account, '查询账号分组', 'BA', '/amei/api/v1/account/group', 'GET', NULL, 0, @now, @now),
  ('amei', @menu_account, '查询账号分组列表', 'BA', '/amei/api/v1/account/groups', 'GET', NULL, 0, @now, @now),
  ('amei', @menu_account, '新增账号分组', 'A', '/amei/api/v1/account/group', 'POST', 'amei:account-group:add', 0, @now, @now),
  ('amei', @menu_account, '修改账号分组', 'A', '/amei/api/v1/account/group', 'PUT', 'amei:account-group:update', 0, @now, @now),
  ('amei', @menu_account, '删除账号分组', 'A', '/amei/api/v1/account/group', 'DELETE', 'amei:account-group:delete', 0, @now, @now)
ON DUPLICATE KEY UPDATE
  `parent_id` = VALUES(`parent_id`),
  `title` = VALUES(`title`),
  `permission` = VALUES(`permission`),
  `updated_at` = VALUES(`updated_at`);
