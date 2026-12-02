ALTER TABLE `account_channel`
  MODIFY COLUMN `quota` bigint DEFAULT NULL;

UPDATE `account_channel`
SET `quota` = -1
WHERE `quota` IS NULL OR `quota` = 0;

ALTER TABLE `account_channel`
  MODIFY COLUMN `quota` bigint NOT NULL DEFAULT -1;
