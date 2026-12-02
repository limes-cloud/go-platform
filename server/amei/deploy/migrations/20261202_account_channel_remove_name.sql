UPDATE `account_channel` AS `channel`
JOIN `account` AS `source_account`
  ON `source_account`.`app` = `channel`.`app`
  AND `source_account`.`id` = `channel`.`account_id`
SET `channel`.`channel_uid` = `source_account`.`user_id`
WHERE `channel`.`channel_code` = 'tieba';

ALTER TABLE `account_channel`
  DROP COLUMN `name`;
