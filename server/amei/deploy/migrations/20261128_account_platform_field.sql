ALTER TABLE `account`
  CHANGE COLUMN `auth` `platform` varchar(32) NOT NULL,
  DROP INDEX `uk_account_user`,
  ADD UNIQUE KEY `uk_account_user` (`app`, `platform`, `user_id`);
