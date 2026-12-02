ALTER TABLE `account`
  DROP INDEX `idx_account_probe`,
  ADD KEY `idx_account_probe` (`app`, `status`, `checked_at`, `id`);
