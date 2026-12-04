-- 将 SEO 推送调度分从 BIGINT 收敛为有符号 INT，降低队列索引大小。

ALTER TABLE `seo_page_push`
  MODIFY COLUMN `sort_score` int NOT NULL DEFAULT 0 COMMENT '调度分，priority - success_count * 101';
