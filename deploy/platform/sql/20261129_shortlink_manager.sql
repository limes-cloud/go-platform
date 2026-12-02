SET NAMES utf8mb4;

INSERT INTO `app`
  (`group_id`, `type`, `logo`, `favicon`, `keyword`, `name`, `show_name`, `private`, `loginable`,
   `status`, `reason`, `description`, `comment`, `setting`, `created_at`, `updated_at`)
VALUES
  (1, 'base', '', '', 'shortlink', '短链服务', '短链服务', 0, 0, 1, NULL, NULL, NULL, '',
   UNIX_TIMESTAMP(), UNIX_TIMESTAMP())
ON DUPLICATE KEY UPDATE
  `type` = VALUES(`type`),
  `name` = VALUES(`name`),
  `show_name` = VALUES(`show_name`),
  `loginable` = VALUES(`loginable`),
  `status` = VALUES(`status`),
  `updated_at` = VALUES(`updated_at`);
