-- Destructive rollback: user rank assignments and post assignments are lost.
ALTER TABLE `sys_user`
  DROP KEY `idx_user_rank`,
  DROP COLUMN `rank_id`;

DROP TABLE IF EXISTS `sys_user_post`;
DROP TABLE IF EXISTS `sys_post`;
DROP TABLE IF EXISTS `sys_rank`;
