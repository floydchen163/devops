CREATE TABLE IF NOT EXISTS `user` (
  `id` BIGINT(20) NOT NULL AUTO_INCREMENT COMMENT 'Id',
  `user_name` VARCHAR(60) NOT NULL COMMENT '用户名',
  `real_name` VARCHAR(60) NULL COMMENT '真实姓名',
  `password` VARCHAR(20) NOT NULL COMMENT '密码',
  `gmt_create` DATETIME NOT NULL COMMENT '创建时间',
  `gmt_modified` DATETIME NOT NULL COMMENT '修改时间',
  PRIMARY KEY (`id`),
  UNIQUE INDEX `unq_user_name` (`user_name`)
) ENGINE = InnoDB;

CREATE TABLE IF NOT EXISTS `app_image_info` (
  `id` BIGINT(20) NOT NULL AUTO_INCREMENT COMMENT 'Id',
  `name` VARCHAR(100) NOT NULL COMMENT '镜像名称',
  `tags` MEDIUMTEXT NOT NULL COMMENT '镜像版本信息',
  `gmt_create` DATETIME NOT NULL COMMENT '创建时间',
  `gmt_modified` DATETIME NOT NULL COMMENT '修改时间',
  PRIMARY KEY (`id`),
  INDEX `idx_name` (`name`)
) ENGINE = InnoDB COMMENT = '应用镜像信息';