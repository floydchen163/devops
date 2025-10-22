CREATE TABLE IF NOT EXISTS `user` (
  `id` BIGINT(20) NOT NULL AUTO_INCREMENT COMMENT 'Id',
  `user_name` VARCHAR(60) NOT NULL COMMENT '用户名',
  `real_name` VARCHAR(60) NULL COMMENT '真实姓名',
  `password` VARCHAR(20) NOT NULL COMMENT '密码',
  `gmt_create` DATETIME NOT NULL COMMENT '创建时间',
  `gmt_modified` DATETIME NOT NULL COMMENT '修改时间',
  PRIMARY KEY (`id`),
  UNIQUE INDEX `unq_user_name` (`user_name`)
) ENGINE = InnoDB default charset utf8mb4;

CREATE TABLE IF NOT EXISTS `role` (
  `id` BIGINT(20) NOT NULL AUTO_INCREMENT,
  `role_name` VARCHAR(60) NULL,
  `gmt_create` DATETIME NOT NULL,
  `gmt_modified` DATETIME NOT NULL,
  PRIMARY KEY (`id`)
) ENGINE = InnoDB default charset utf8mb4;

CREATE TABLE IF NOT EXISTS `user_role` (
  `id` BIGINT(20) NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT(20) NOT NULL,
  `role_id` BIGINT(20) NOT NULL,
  `gmt_modified` DATETIME NOT NULL,
  `gmt_create` DATETIME NOT NULL,
  PRIMARY KEY (`id`)
) ENGINE = InnoDB default charset utf8mb4;

CREATE TABLE IF NOT EXISTS `app_image_info` (
  `id` BIGINT(20) NOT NULL AUTO_INCREMENT COMMENT 'Id',
  `name` VARCHAR(100) NOT NULL COMMENT '镜像名称',
  `tags` MEDIUMTEXT NOT NULL COMMENT '镜像版本信息',
  `gmt_create` DATETIME NOT NULL COMMENT '创建时间',
  `gmt_modified` DATETIME NOT NULL COMMENT '修改时间',
  PRIMARY KEY (`id`),
  INDEX `idx_name` (`name`)
) ENGINE = InnoDB COMMENT = '应用镜像信息' default charset utf8mb4;

CREATE TABLE IF NOT EXISTS `apply_deploy` (
  `id` BIGINT(20) NOT NULL AUTO_INCREMENT,
  `app_name` VARCHAR(60) NOT NULL COMMENT '应用名称',
  `from_image_version` VARCHAR(200) NULL COMMENT '提交前版本镜像',
  `image_version` VARCHAR(200) NOT NULL COMMENT '对应harbor镜像',
  `from_replicas` INT NOT NULL COMMENT '提交前副本数',
  `replicas` INT NOT NULL COMMENT '实例数',
  `apply_id` BIGINT(20) NOT NULL COMMENT '申请者id',
  `description` TEXT NULL COMMENT '描述',
  `status` TINYINT(2) NOT NULL COMMENT '状态： 1：待批准， 2：同意， 3：拒绝',
  `operator_id` BIGINT(20) NULL COMMENT '审批者id',
  `publish_time` DATETIME NULL COMMENT '发布时间',
  `reject_reason` TEXT NULL,
  `gmt_create` DATETIME NOT NULL,
  `gmt_modified` DATETIME NOT NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_app_name_version` (`app_name` ASC, `image_version` ASC)
) ENGINE = InnoDB COMMENT = '申请发布' default charset utf8mb4;

alter table apply_deploy add column `resources` varchar(30) not null default 'deployments';

CREATE TABLE IF NOT EXISTS `service_line` (
  `id` BIGINT(20) NOT NULL AUTO_INCREMENT COMMENT 'id',
  `service_line_name` VARCHAR(100) NOT NULL COMMENT '业务线名称',
  `gmt_create` DATETIME NOT NULL COMMENT '创建时间',
  `gmt_modified` DATETIME NOT NULL COMMENT '修改时间',
  `namespace` varchar(128) default null comment '命名空间',
  PRIMARY KEY (`id`)
) ENGINE = InnoDB COMMENT = '业务线' default charset utf8mb4;

CREATE TABLE IF NOT EXISTS `app` (
  `id` BIGINT(20) NOT NULL AUTO_INCREMENT,
  `app_name` VARCHAR(100) NOT NULL COMMENT '应用名称',
  `image_path` VARCHAR(200) NULL COMMENT '镜像地址',
  `service_line_id` BIGINT(20) NULL COMMENT '业务线id',
  `service_name` VARCHAR(60) NULL COMMENT '对应nacos服务名称',
  `img_version`  VARCHAR(100) NULL COMMENT '对应镜像版本',
  `gmt_create` DATETIME NOT NULL COMMENT '创建时间',
  `gmt_modified` DATETIME NOT NULL COMMENT '修改时间',
  PRIMARY KEY (`id`),
  INDEX `idx_app_name` (`app_name` ASC)
) ENGINE = InnoDB COMMENT = '应用' default charset utf8mb4;

alter table app add column `app_status` tinyint(2) not null default 1;
alter table app add column `resources` varchar(30) not null default 'deployments';

CREATE TABLE IF NOT EXISTS `user_service_line` (
  `id` BIGINT(20) NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT(20) NOT NULL COMMENT '用户ID',
  `service_line_id` BIGINT(20) NOT NULL COMMENT '业务线ID',
  `gmt_create` DATETIME NOT NULL COMMENT '创建时间',
  `gmt_modified` DATETIME NOT NULL COMMENT '修改时间',
  PRIMARY KEY (`id`)
) ENGINE = InnoDB COMMENT = '用户业务线关系表' default charset utf8mb4;

CREATE TABLE IF NOT EXISTS `deploy_forbidden_rule` (
  `id` BIGINT(20) NOT NULL AUTO_INCREMENT,
  `rule_name` VARCHAR(60) NOT NULL,
  `from_date` DATETIME NOT NULL,
  `end_date` DATETIME NOT NULL,
  `gmt_create` DATETIME NOT NULL,
  `gmt_modified` DATETIME NOT NULL,
  PRIMARY KEY (`id`))
ENGINE = InnoDB COMMENT = '发布禁止表' default charset utf8mb4;

insert into role(id, role_name, gmt_create, gmt_modified) values (1, 'ADMIN', now(),now());
insert into role(id, role_name, gmt_create, gmt_modified) values (2, 'RPM', now(),now());
insert into role(id, role_name, gmt_create, gmt_modified) values (3, 'OPS', now(),now());

insert into `user`(id, user_name, real_name, password, gmt_create, gmt_modified)values(1, 'admin', 'Admin', 'HellHadp', now(),now());
insert into `user`(id, user_name, real_name, password, gmt_create, gmt_modified)values(2, 'rpm', 'RPM', 'HellHadp', now(),now());
insert into `user`(id, user_name, real_name, password, gmt_create, gmt_modified)values(3, 'ops', 'ops', 'HellHadp', now(),now());

insert into `user_role`(id, user_id, role_id, gmt_create, gmt_modified) values (0, 1, 1, now(),now());
insert into `user_role`(id, user_id, role_id, gmt_create, gmt_modified) values (0, 2, 2, now(),now());
insert into `user_role`(id, user_id, role_id, gmt_create, gmt_modified) values (0, 3, 3, now(),now());

CREATE TABLE IF NOT EXISTS `node` (
    `id` BIGINT(20) NOT NULL AUTO_INCREMENT,
    `node_name` VARCHAR(36) NULL COMMENT '节点名称',
    `ip` VARCHAR(32) NOT NULL COMMENT '节点ip',
    `url` VARCHAR(256) NOT NULL COMMENT 'url地址',
    `status` TINYINT(1) NOT NULL DEFAULT 0 COMMENT '节点状态',
    `container_running` INT NOT NULL DEFAULT 0 COMMENT '运行容器数',
    `container_paused` INT NOT NULL DEFAULT 0 COMMENT '容器暂停数',
    `container_stop` INT NOT NULL DEFAULT 0 COMMENT '容器停止数',
    `images` INT NOT NULL DEFAULT 0 COMMENT '镜像数',
    `kernel_version` VARCHAR(36) NULL COMMENT '内核版本',
    `cpus` INT NOT NULL DEFAULT 0 COMMENT 'CPU数',
    `memory_total` BIGINT(20) NOT NULL DEFAULT 0 COMMENT '总内存数',
    `server_version` VARCHAR(20) NULL COMMENT 'docker版本',
    `service_line_id` bigint(20) not null default 1 COMMENT '所属业务线',
    `gmt_create` DATETIME NULL COMMENT '创建时间',
    `gmt_modified` DATETIME NULL COMMENT '修改时间',
     PRIMARY KEY (`id`)
) ENGINE = InnoDB default charset utf8mb4;

CREATE TABLE IF NOT EXISTS `container` (
    `id` BIGINT(20) NOT NULL AUTO_INCREMENT,
    `node_id` BIGINT(20) NOT NULL COMMENT '节点ID',
    `container_id` VARCHAR(64) NOT NULL COMMENT '容器id',
    `container_name` VARCHAR(128) NOT NULL COMMENT '容器名称',
    `container_image` VARCHAR(256) NOT NULL COMMENT '镜像',
    `image_version` VARCHAR(64) NULL COMMENT '镜像版本',
    `status` TINYINT(1) NOT NULL COMMENT '容器状态',
    `status_info` VARCHAR(128) NULL COMMENT '容器状态文字版本',
    `ports` TEXT NULL COMMENT '端口信息',
    `mount` TEXT NULL COMMENT '挂载信息',
    `command` VARCHAR(2048) NOT NULL COMMENT '命令',
    `create_time` DATETIME NOT NULL COMMENT '创建时间',
    `target_status` tinyint(1) default 0 comment '期待状态',
    `target_status_time` DATETIME default null comment '期待状态开始时间',
    `gmt_create` DATETIME NOT NULL COMMENT '记录创建时间',
    `gmt_modified` DATETIME NOT NULL COMMENT '记录修改时间',
    PRIMARY KEY (`id`),
    INDEX `idx_node_id` (`node_id`),
    INDEX `idx_container_name` (`container_name`),
    unique key `uniq_container_id` (`container_id`)
) ENGINE = InnoDB COMMENT = '容器表' default charset utf8mb4;

CREATE TABLE IF NOT EXISTS `app_template` (
    `id` BIGINT(20) NOT NULL AUTO_INCREMENT COMMENT 'Id',
    `app_id` BIGINT(20) NOT NULL COMMENT '应用id',
    `app_name` VARCHAR(45) NOT NULL COMMENT '应用名称',
    `shell` TEXT NULL COMMENT '执行指令',
    `image` VARCHAR(256) NOT NULL COMMENT '镜像信息',
    `envs` TEXT NULL COMMENT '环境变量,json',
    `ports` TEXT NULL COMMENT '端口映射,json',
    `mounts` TEXT NULL COMMENT '挂载信息,json',
    `network_mode` VARCHAR(45) NOT NULL COMMENT '网络模式',
    `health` TEXT NULL COMMENT '健康检查信息,json',
    `health_check_url` VARCHAR(128) NULL COMMENT '外部健康检查url',
    `health_check_type` TINYINT(1) NULL COMMENT '外部健康检查类型，1：UP状态， 2：200状态码',
    `health_check_path` VARCHAR(60) NULL COMMENT '外部健康检查路径，默认 /',
    `close_wait` INT NOT NULL COMMENT '关闭等待时间，单位秒',
    `restart_policy` VARCHAR(20) NOT NULL COMMENT '重启策略，always，default',
    `has_seq` TINYINT(1) NOT NULL DEFAULT 0 COMMENT '是否需要有序',
    `cpus` DECIMAL(2,1) not null default 0.0 comment 'docker CPU核数',
    `memory` int not null default 0 comment 'docker内存数，单位mb',
    `gmt_create` DATETIME NULL,
    `gmt_modified` DATETIME NULL,
    PRIMARY KEY (`id`),
    INDEX `idx_app_id` (`app_id`)
) ENGINE = InnoDB default charset utf8mb4;

alter table app_template add column `privileged` TINYINT(1) not null default 1 comment '是否使用特权模式';
alter table app_template add column `user` VARCHAR(64) null comment '启动用户';
alter table app_template add column `cmd_enabled` tinyint(1) not null default 0 comment '是否开启命令';
alter table app_template add column `cmd_text` VARCHAR(256) null comment '命令内容';
alter table app_template add column `cmd_args` mediumtext null comment '命令参数';

CREATE TABLE IF NOT EXISTS `node_log` (
    `id` BIGINT(20) NOT NULL AUTO_INCREMENT,
    `node_id` BIGINT(20) NOT NULL,
    `log` MEDIUMTEXT NULL,
    `gmt_create` DATETIME NULL,
    `gmt_modified` DATETIME NULL,
    PRIMARY KEY (`id`),
    INDEX `idx_node_id` (`node_id`)
) ENGINE = InnoDB default charset utf8mb4;

CREATE TABLE IF NOT EXISTS `health_status`
(
    `id`            BIGINT(20)  NOT NULL AUTO_INCREMENT,
    `health_status` TINYINT     NULL COMMENT '健康检查状态',
    `app_name`  VARCHAR(255) NULL COMMENT '应用名称',
    `instance`      VARCHAR(255) NULL COMMENT '实例',
    `gmt_create`    DATETIME     NULL COMMENT '创建时间',
    `gmt_modified`  DATETIME     NULL COMMENT '修改时间',
    PRIMARY KEY (`id`),
    INDEX `idx_app_name` (`app_name`)
) ENGINE = InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS `alarm_config`
(
    `id`           BIGINT(20)   NOT NULL AUTO_INCREMENT,
    `app_name`     VARCHAR(255) NOT NULL COMMENT '应用名称',
    `enable`       boolean   NOT NULL default true COMMENT '报警是否启用',
    `restart`      boolean   NOT NULL default false COMMENT '自动重启',
    `alarm_token`  text NULL COMMENT '报警token',
    `receivers`    text    NULL  COMMENT '报警接收者',
    `gmt_create`   DATETIME     NULL COMMENT '创建时间',
    `gmt_modified` DATETIME     NULL COMMENT '修改时间',
    PRIMARY KEY (`id`),
    INDEX `idx_app_name` (`app_name`)
) ENGINE = InnoDB DEFAULT CHARSET=utf8mb4;

create table if not exists `deploy_log`
(
    `id`       BIGINT(20)   NOT NULL AUTO_INCREMENT,
    `app_name` VARCHAR(255) NOT NULL COMMENT '应用名称',
    `instance` VARCHAR(255) NULL COMMENT '实例',
    `gmt_create`    DATETIME     NULL COMMENT '创建时间',
    `gmt_modified`  DATETIME     NULL COMMENT '修改时间',
    PRIMARY KEY (`id`),
    INDEX `idx_gmt_create` (`gmt_create`),
    INDEX `idx_app_name` (`app_name`)
) ENGINE = InnoDB DEFAULT CHARSET=utf8mb4;

alter table deploy_log add column creator_id bigint(20) null comment '创建者';

create table if not exists `line_node` (
    `id` bigint(20) not null auto_increment,
    `line_id` bigint(20) not null comment '业务线id',
    `node_id` bigint(20) not null comment '节点id',
    `gmt_create` datetime null COMMENT '创建时间',
    `gmt_modified` datetime null COMMENT '修改时间',
    primary key (`id`),
    unique key `uniq_line_node` (`node_id`, `line_id`)
) ENGINE = InnoDB default charset utf8mb4;

insert into line_node select '0', service_line_id, id, gmt_create, gmt_modified from node;
alter table node drop column service_line_id;

create table if not exists `config` (
    `id` bigint(20) not null auto_increment,
    `config_name` varchar(128) not null comment '配置名称',
    `config_desc` varchar(256) not null comment '配置描述',
    `content` mediumtext not null comment '配置内容',
    `gmt_create` datetime null COMMENT '创建时间',
    `gmt_modified` datetime null COMMENT '修改时间',
    primary key (`id`),
    unique key `uniq_config_name` (`config_name`)
) ENGINE = InnoDB default charset utf8mb4;

alter table config add column `is_parse_vals` tinyint(1) not null default 0 comment '是否变量解析';

create table if not exists `app_copy_file` (
    `id` bigint(20) not null auto_increment,
    `app_id` bigint(20) not null comment '应用id',
    `config_id` bigint(20) not null comment '配置id',
    `mapper_file_path` varchar(512) not null comment '文件路径',
    `gmt_create` datetime null COMMENT '创建时间',
    `gmt_modified` datetime null COMMENT '修改时间',
    primary key (`id`),
    unique key `uniq_app_id_config_id` (`app_id`, `mapper_file_path`)
) ENGINE = InnoDB default charset utf8mb4;

alter table user add column `status` tinyint(1) not null default 1 comment '状态，1：正常，2：锁定';

create table if not exists `login_error_count`
(
    `id`          BIGINT(20)   NOT NULL AUTO_INCREMENT,
    `user_id`     BIGINT(20)   NOT NULL COMMENT '用户id',
    `count`       INT(11)      NOT NULL DEFAULT 0 COMMENT '错误次数',
    `login_time`  Date         NOT NULL COMMENT '登录日期',
    `gmt_create`  DATETIME     NULL COMMENT '创建时间',
    `gmt_modified` DATETIME    NULL COMMENT '修改时间',
    primary key (`id`),
    unique key `uniq_user_id_login_time` (`user_id`, `login_time`)
) ENGINE = InnoDB default charset utf8mb4;

create table if not exists `apply_deploy_node_info` (
    `id` bigint(20) not null auto_increment,
    `apply_id` bigint(20) not null comment '申请单id',
    `node_id` bigint(20) not null comment '节点id',
    `node_ip` varchar(60) not null comment '节点ip',
    `status` tinyint(1) not null default 1 comment '节点状态，1：待部署，2：部署中，3：部署成功，4：部署失败',
    `logs` MEDIUMTEXT comment '发布信息',
    `gmt_create`  DATETIME     NULL COMMENT '创建时间',
    `gmt_modified` DATETIME    NULL COMMENT '修改时间',
    primary key (`id`),
    unique key `uniq_apply_node_id_key` (`apply_id`, `node_id`)
) ENGINE = InnoDB default charset utf8mb4;

create table if not exists `service_line_deploy_time_config` (
    `id` bigint(20) not null auto_increment,
    `line_id` bigint(20) not null comment '业务线id',
    `week_day` tinyint(1) not null comment '星期几',
    `from_time` time not null comment '开始时间',
    `to_time` time not null comment '结束时间',
    `gmt_create` datetime null comment '创建时间',
    `gmt_modified` datetime null comment '修改时间',
    primary key (`id`),
    key `uniq_line_id_week_day` (`line_id`, `week_day`)
) ENGINE = InnoDB default charset utf8mb4;

alter table apply_deploy_node_info add app_name varchar(60) null comment '应用名称' after apply_id;
alter table apply_deploy_node_info add index idx_app_name_modified_time (app_name, gmt_modified);
update apply_deploy_node_info adni left join apply_deploy ad on adni.apply_id = ad.id set adni.app_name = ad.app_name;