-- MySQL dump 10.13  Distrib 8.0.13, for linux-glibc2.12 (x86_64)
--
-- Host: localhost    Database: devops
-- ------------------------------------------------------
-- Server version	8.0.13

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
 SET NAMES utf8mb4 ;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;
SET @MYSQLDUMP_TEMP_LOG_BIN = @@SESSION.SQL_LOG_BIN;
SET @@SESSION.SQL_LOG_BIN= 0;

--
-- GTID state at the beginning of the backup 
--

SET @@GLOBAL.GTID_PURGED=/*!80000 '+'*/ 'b4cef247-825e-11f0-8948-00163ea922f7:5-3079,
fa7d02cf-824f-11f0-823f-e454e8a52d84:1-47642';

--
-- Table structure for table `alarm_config`
--

DROP TABLE IF EXISTS `alarm_config`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
 SET character_set_client = utf8mb4 ;
CREATE TABLE `alarm_config` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `app_name` varchar(255) NOT NULL COMMENT '应用名称',
  `enable` tinyint(1) NOT NULL DEFAULT '1' COMMENT '报警是否启用',
  `restart` tinyint(1) NOT NULL DEFAULT '0' COMMENT '自动重启',
  `alarm_token` text COMMENT '报警token',
  `receivers` text COMMENT '报警接收者',
  `gmt_create` datetime DEFAULT NULL COMMENT '创建时间',
  `gmt_modified` datetime DEFAULT NULL COMMENT '修改时间',
  PRIMARY KEY (`id`),
  KEY `idx_app_name` (`app_name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `alarm_config`
--

LOCK TABLES `alarm_config` WRITE;
/*!40000 ALTER TABLE `alarm_config` DISABLE KEYS */;
/*!40000 ALTER TABLE `alarm_config` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `app`
--

DROP TABLE IF EXISTS `app`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
 SET character_set_client = utf8mb4 ;
CREATE TABLE `app` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `app_name` varchar(100) NOT NULL COMMENT '应用名称',
  `image_path` varchar(200) DEFAULT NULL COMMENT '镜像地址',
  `service_line_id` bigint(20) DEFAULT NULL COMMENT '业务线id',
  `service_name` varchar(60) DEFAULT NULL COMMENT '对应nacos服务名称',
  `img_version` varchar(100) DEFAULT NULL COMMENT '对应镜像版本',
  `gmt_create` datetime NOT NULL COMMENT '创建时间',
  `gmt_modified` datetime NOT NULL COMMENT '修改时间',
  `app_status` tinyint(2) NOT NULL DEFAULT '1',
  `resources` varchar(30) NOT NULL DEFAULT 'deployments',
  PRIMARY KEY (`id`),
  KEY `idx_app_name` (`app_name`)
) ENGINE=InnoDB AUTO_INCREMENT=9 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='应用';
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `app`
--

LOCK TABLES `app` WRITE;
/*!40000 ALTER TABLE `app` DISABLE KEYS */;
INSERT INTO `app` VALUES (1,'nacos','harbor.lyzhyun.com/x86/nacos-server',1,NULL,'v2.3.2-slim','2025-10-16 14:06:56','2025-10-16 14:06:56',0,''),(3,'mysql8-43','harbor.lyzhyun.com/x86/mysql',1,NULL,'8.0.43','2025-10-16 14:27:25','2025-10-16 14:27:25',0,''),(5,'kafka3.7.2','harbor.lyzhyun.com/x86/kafka',1,NULL,'3.7.2','2025-10-16 15:38:12','2025-10-16 15:38:12',0,''),(7,'xxljob','harbor.lyzhyun.com/x86/xxl-job-admin',1,NULL,'2.4.0','2025-10-16 16:56:45','2025-10-16 16:56:45',0,'');
/*!40000 ALTER TABLE `app` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `app_copy_file`
--

DROP TABLE IF EXISTS `app_copy_file`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
 SET character_set_client = utf8mb4 ;
CREATE TABLE `app_copy_file` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `app_id` bigint(20) NOT NULL COMMENT '应用id',
  `config_id` bigint(20) NOT NULL COMMENT '配置id',
  `mapper_file_path` varchar(512) NOT NULL COMMENT '文件路径',
  `gmt_create` datetime DEFAULT NULL COMMENT '创建时间',
  `gmt_modified` datetime DEFAULT NULL COMMENT '修改时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_app_id_config_id` (`app_id`,`mapper_file_path`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `app_copy_file`
--

LOCK TABLES `app_copy_file` WRITE;
/*!40000 ALTER TABLE `app_copy_file` DISABLE KEYS */;
/*!40000 ALTER TABLE `app_copy_file` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `app_image_info`
--

DROP TABLE IF EXISTS `app_image_info`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
 SET character_set_client = utf8mb4 ;
CREATE TABLE `app_image_info` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT COMMENT 'Id',
  `name` varchar(100) NOT NULL COMMENT '镜像名称',
  `tags` mediumtext NOT NULL COMMENT '镜像版本信息',
  `gmt_create` datetime NOT NULL COMMENT '创建时间',
  `gmt_modified` datetime NOT NULL COMMENT '修改时间',
  PRIMARY KEY (`id`),
  KEY `idx_name` (`name`)
) ENGINE=InnoDB AUTO_INCREMENT=1840 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='应用镜像信息';
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `app_image_info`
--

LOCK TABLES `app_image_info` WRITE;
/*!40000 ALTER TABLE `app_image_info` DISABLE KEYS */;
INSERT INTO `app_image_info` VALUES (1828,'arm64/mysql','[{\"id\":21493,\"artifact_id\":82827,\"name\":\"8.0.43\",\"pull_time\":\"0001-01-01T00:00:00Z\",\"push_time\":\"2025-10-15T00:54:52.943Z\"}]','2025-10-15 08:54:53','2025-10-15 09:01:01'),(1829,'arm64/openjdk','[{\"id\":21497,\"artifact_id\":82833,\"name\":\"17-jdk-slim\",\"pull_time\":\"0001-01-01T00:00:00Z\",\"push_time\":\"2025-10-15T01:06:16.941Z\"},{\"id\":21496,\"artifact_id\":82831,\"name\":\"8-jre-slim\",\"pull_time\":\"0001-01-01T00:00:00Z\",\"push_time\":\"2025-10-15T01:04:58.359Z\"}]','2025-10-15 09:04:58','2025-10-16 16:51:05'),(1830,'arm64/centos','[{\"id\":21498,\"artifact_id\":82834,\"name\":\"7\",\"pull_time\":\"0001-01-01T00:00:00Z\",\"push_time\":\"2025-10-15T01:12:46.807Z\"}]','2025-10-15 09:12:47','2025-10-15 09:12:47'),(1831,'arm64/nacos-server','[{\"id\":21500,\"artifact_id\":82836,\"name\":\"v2.3.2-slim\",\"pull_time\":\"0001-01-01T00:00:00Z\",\"push_time\":\"2025-10-15T01:25:00.582Z\"}]','2025-10-15 09:25:00','2025-10-15 10:09:50'),(1832,'x86/nacos-server','[{\"id\":21503,\"artifact_id\":82848,\"name\":\"v2.3.2-slim\",\"pull_time\":\"0001-01-01T00:00:00Z\",\"push_time\":\"2025-10-15T02:12:08.893Z\"}]','2025-10-15 10:12:09','2025-10-16 14:24:23'),(1833,'x86/mysql','[{\"id\":21504,\"artifact_id\":82849,\"name\":\"8.0.43\",\"pull_time\":\"0001-01-01T00:00:00Z\",\"push_time\":\"2025-10-15T02:22:38.472Z\"}]','2025-10-15 10:22:38','2025-10-16 14:30:07'),(1834,'arm64/devops','[{\"id\":21549,\"artifact_id\":82947,\"name\":\"1.1.4.7_docker\",\"pull_time\":\"0001-01-01T00:00:00Z\",\"push_time\":\"2025-10-16T05:40:48.189Z\"}]','2025-10-16 11:51:37','2025-10-16 13:44:43'),(1835,'x86/devops','[{\"id\":21551,\"artifact_id\":82946,\"name\":\"1.1.4.7_docker\",\"pull_time\":\"0001-01-01T00:00:00Z\",\"push_time\":\"2025-10-16T05:40:46.393Z\"}]','2025-10-16 12:35:36','2025-10-16 12:35:36'),(1836,'arm64/kafka','[{\"id\":21554,\"artifact_id\":82953,\"name\":\"3.7.2\",\"pull_time\":\"0001-01-01T00:00:00Z\",\"push_time\":\"2025-10-16T07:03:16.685Z\"}]','2025-10-16 15:03:17','2025-10-16 15:37:44'),(1837,'x86/kafka','[{\"id\":21555,\"artifact_id\":82954,\"name\":\"3.7.2\",\"pull_time\":\"0001-01-01T00:00:00Z\",\"push_time\":\"2025-10-16T07:36:15.736Z\"}]','2025-10-16 15:36:16','2025-10-16 15:43:27'),(1838,'x86/xxl-job-admin','[{\"id\":21557,\"artifact_id\":82956,\"name\":\"2.4.0\",\"pull_time\":\"0001-01-01T00:00:00Z\",\"push_time\":\"2025-10-16T08:47:49.13Z\"}]','2025-10-16 16:47:49','2025-10-16 16:58:14'),(1839,'arm64/xxl-job-admin','[{\"id\":21558,\"artifact_id\":82957,\"name\":\"2.4.0\",\"pull_time\":\"0001-01-01T00:00:00Z\",\"push_time\":\"2025-10-16T08:52:09.58Z\"}]','2025-10-16 16:52:09','2025-10-16 16:54:10');
/*!40000 ALTER TABLE `app_image_info` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `app_template`
--

DROP TABLE IF EXISTS `app_template`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
 SET character_set_client = utf8mb4 ;
CREATE TABLE `app_template` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT COMMENT 'Id',
  `app_id` bigint(20) NOT NULL COMMENT '应用id',
  `app_name` varchar(45) NOT NULL COMMENT '应用名称',
  `shell` text COMMENT '执行指令',
  `image` varchar(256) NOT NULL COMMENT '镜像信息',
  `envs` text COMMENT '环境变量,json',
  `ports` text COMMENT '端口映射,json',
  `mounts` text COMMENT '挂载信息,json',
  `network_mode` varchar(45) NOT NULL COMMENT '网络模式',
  `health` text COMMENT '健康检查信息,json',
  `health_check_url` varchar(128) DEFAULT NULL COMMENT '外部健康检查url',
  `health_check_type` tinyint(1) DEFAULT NULL COMMENT '外部健康检查类型，1：UP状态， 2：200状态码',
  `health_check_path` varchar(60) DEFAULT NULL COMMENT '外部健康检查路径，默认 /',
  `close_wait` int(11) NOT NULL COMMENT '关闭等待时间，单位秒',
  `restart_policy` varchar(20) NOT NULL COMMENT '重启策略，always，default',
  `has_seq` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否需要有序',
  `cpus` decimal(2,1) NOT NULL DEFAULT '0.0' COMMENT 'docker CPU核数',
  `memory` int(11) NOT NULL DEFAULT '0' COMMENT 'docker内存数，单位mb',
  `gmt_create` datetime DEFAULT NULL,
  `gmt_modified` datetime DEFAULT NULL,
  `privileged` tinyint(1) NOT NULL DEFAULT '1' COMMENT '是否使用特权模式',
  `user` varchar(64) DEFAULT NULL COMMENT '启动用户',
  PRIMARY KEY (`id`),
  KEY `idx_app_id` (`app_id`)
) ENGINE=InnoDB AUTO_INCREMENT=9 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `app_template`
--

LOCK TABLES `app_template` WRITE;
/*!40000 ALTER TABLE `app_template` DISABLE KEYS */;
INSERT INTO `app_template` VALUES (1,1,'nacos','','x86/nacos-server','{\"MODE\":\"standalone\",\"NACOS_AUTH_ENABLE\":\"true\",\"NACOS_AUTH_IDENTITY_KEY\":\"securityIdentityBeihuan\",\"NACOS_AUTH_IDENTITY_VALUE\":\"securityBeihuan\",\"NACOS_AUTH_TOKEN\":\"SecretKey012345678901234567890123456789012345678901234567890123456789\",\"PREFER_HOST_NAME\":\"hostname\"}','[{\"publicPort\":\"18848\",\"privatePort\":\"8848\"}]','','default','','18848',3,'/',60,'always',0,0.0,0,'2025-10-16 14:17:49','2025-10-16 14:17:49',1,''),(3,3,'mysql8-43','','x86/mysql','{\"MYSQL_ROOT_PASSWORD\":\"root123\"}','[{\"publicPort\":\"3317\",\"privatePort\":\"3306\"}]','[{\"source\":\"/data/mysql/data\",\"destination\":\"/var/lib/mysql\"}]','default','','3317',3,'/',60,'always',0,0.0,0,'2025-10-16 14:29:48','2025-10-16 14:29:48',1,''),(5,5,'kafka3.7.2','','x86/kafka','{\"KAFKA_ADVERTISED_LISTENERS\":\"PLAINTEXT://192.168.8.44:9092\",\"KAFKA_CONTROLLER_LISTENER_NAMES\":\"CONTROLLER\",\"KAFKA_CONTROLLER_QUORUM_VOTERS\":\"1@127.0.0.1:9093\",\"KAFKA_GROUP_INITIAL_REBALANCE_DELAY_MS\":\"0\",\"KAFKA_INTER_BROKER_LISTENER_NAME\":\"PLAINTEXT\",\"KAFKA_LISTENERS\":\"PLAINTEXT://0.0.0.0:9092,CONTROLLER://0.0.0.0:9093\",\"KAFKA_LISTENER_SECURITY_PROTOCOL_MAP\":\"PLAINTEXT:PLAINTEXT,CONTROLLER:PLAINTEXT\",\"KAFKA_NODE_ID\":\"1\",\"KAFKA_NUM_PARTITIONS\":\"1\",\"KAFKA_OFFSETS_TOPIC_REPLICATION_FACTOR\":\"1\",\"KAFKA_PROCESS_ROLES\":\"broker,controller\",\"KAFKA_TRANSACTION_STATE_LOG_MIN_ISR\":\"1\",\"KAFKA_TRANSACTION_STATE_LOG_REPLICATION_FACTOR\":\"1\"}','[{\"publicPort\":\"9092\",\"privatePort\":\"9092\"},{\"publicPort\":\"9093\",\"privatePort\":\"9093\"}]','[{\"source\":\"/data/kafka/data\",\"destination\":\"/var/lib/kafka/data\"},{\"source\":\"/data/kafka/data2\",\"destination\":\"/tmp/kraft-combined-logs\"}]','default','','9092',3,'/',60,'always',0,0.0,0,'2025-10-16 15:41:48','2025-10-16 15:52:21',1,''),(7,7,'xxljob','','x86/xxl-job-admin','{\"SPRING_DATASOURCE_PASSWORD\":\"Hell0Hadp\",\"SPRING_DATASOURCE_URL\":\"jdbc:mysql://192.168.8.44:3306/xxl_job?useUnicode=true\\u0026characterEncoding=UTF-8\\u0026autoReconnect=true\\u0026serverTimezone=Asia/Shanghai\",\"SPRING_DATASOURCE_USERNAME\":\"root\"}','[{\"publicPort\":\"8088\",\"privatePort\":\"8080\"}]','','default','','8088',3,'/',60,'always',0,0.0,0,'2025-10-16 16:58:01','2025-10-16 16:58:01',1,'');
/*!40000 ALTER TABLE `app_template` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `apply_deploy`
--

DROP TABLE IF EXISTS `apply_deploy`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
 SET character_set_client = utf8mb4 ;
CREATE TABLE `apply_deploy` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `app_name` varchar(60) NOT NULL COMMENT '应用名称',
  `from_image_version` varchar(200) DEFAULT NULL COMMENT '提交前版本镜像',
  `image_version` varchar(200) NOT NULL COMMENT '对应harbor镜像',
  `from_replicas` int(11) NOT NULL COMMENT '提交前副本数',
  `replicas` int(11) NOT NULL COMMENT '实例数',
  `apply_id` bigint(20) NOT NULL COMMENT '申请者id',
  `description` text COMMENT '描述',
  `status` tinyint(2) NOT NULL COMMENT '状态： 1：待批准， 2：同意， 3：拒绝',
  `operator_id` bigint(20) DEFAULT NULL COMMENT '审批者id',
  `publish_time` datetime DEFAULT NULL COMMENT '发布时间',
  `reject_reason` text,
  `gmt_create` datetime NOT NULL,
  `gmt_modified` datetime NOT NULL,
  `resources` varchar(30) NOT NULL DEFAULT 'deployments',
  PRIMARY KEY (`id`),
  KEY `idx_app_name_version` (`app_name`,`image_version`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='申请发布';
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `apply_deploy`
--

LOCK TABLES `apply_deploy` WRITE;
/*!40000 ALTER TABLE `apply_deploy` DISABLE KEYS */;
/*!40000 ALTER TABLE `apply_deploy` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `apply_deploy_node_info`
--

DROP TABLE IF EXISTS `apply_deploy_node_info`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
 SET character_set_client = utf8mb4 ;
CREATE TABLE `apply_deploy_node_info` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `apply_id` bigint(20) NOT NULL COMMENT '申请单id',
  `app_name` varchar(60) DEFAULT NULL COMMENT '应用名称',
  `node_id` bigint(20) NOT NULL COMMENT '节点id',
  `node_ip` varchar(60) NOT NULL COMMENT '节点ip',
  `status` tinyint(1) NOT NULL DEFAULT '1' COMMENT '节点状态，1：待部署，2：部署中，3：部署成功，4：部署失败',
  `logs` mediumtext COMMENT '发布信息',
  `gmt_create` datetime DEFAULT NULL COMMENT '创建时间',
  `gmt_modified` datetime DEFAULT NULL COMMENT '修改时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_apply_node_id_key` (`apply_id`,`node_id`),
  KEY `idx_app_name_modified_time` (`app_name`,`gmt_modified`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `apply_deploy_node_info`
--

LOCK TABLES `apply_deploy_node_info` WRITE;
/*!40000 ALTER TABLE `apply_deploy_node_info` DISABLE KEYS */;
/*!40000 ALTER TABLE `apply_deploy_node_info` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `config`
--

DROP TABLE IF EXISTS `config`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
 SET character_set_client = utf8mb4 ;
CREATE TABLE `config` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `config_name` varchar(128) NOT NULL COMMENT '配置名称',
  `config_desc` varchar(256) NOT NULL COMMENT '配置描述',
  `content` mediumtext NOT NULL COMMENT '配置内容',
  `is_parse_vals` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否解析变量',
  `gmt_create` datetime DEFAULT NULL COMMENT '创建时间',
  `gmt_modified` datetime DEFAULT NULL COMMENT '修改时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_config_name` (`config_name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `config`
--

LOCK TABLES `config` WRITE;
/*!40000 ALTER TABLE `config` DISABLE KEYS */;
/*!40000 ALTER TABLE `config` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `container`
--

DROP TABLE IF EXISTS `container`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
 SET character_set_client = utf8mb4 ;
CREATE TABLE `container` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `node_id` bigint(20) NOT NULL COMMENT '节点ID',
  `container_id` varchar(64) NOT NULL COMMENT '容器id',
  `container_name` varchar(128) NOT NULL COMMENT '容器名称',
  `container_image` varchar(256) NOT NULL COMMENT '镜像',
  `image_version` varchar(64) DEFAULT NULL COMMENT '镜像版本',
  `status` tinyint(1) NOT NULL COMMENT '容器状态',
  `status_info` varchar(128) DEFAULT NULL COMMENT '容器状态文字版本',
  `ports` text COMMENT '端口信息',
  `mount` text COMMENT '挂载信息',
  `command` varchar(2048) NOT NULL COMMENT '命令',
  `create_time` datetime NOT NULL COMMENT '创建时间',
  `target_status` tinyint(1) DEFAULT '0' COMMENT '期待状态',
  `target_status_time` datetime DEFAULT NULL COMMENT '期待状态开始时间',
  `gmt_create` datetime NOT NULL COMMENT '记录创建时间',
  `gmt_modified` datetime NOT NULL COMMENT '记录修改时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_container_id` (`container_id`),
  KEY `idx_node_id` (`node_id`),
  KEY `idx_container_name` (`container_name`)
) ENGINE=InnoDB AUTO_INCREMENT=41 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='容器表';
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `container`
--

LOCK TABLES `container` WRITE;
/*!40000 ALTER TABLE `container` DISABLE KEYS */;
/*!40000 ALTER TABLE `container` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `deploy_forbidden_rule`
--

DROP TABLE IF EXISTS `deploy_forbidden_rule`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
 SET character_set_client = utf8mb4 ;
CREATE TABLE `deploy_forbidden_rule` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `rule_name` varchar(60) NOT NULL,
  `from_date` datetime NOT NULL,
  `end_date` datetime NOT NULL,
  `gmt_create` datetime NOT NULL,
  `gmt_modified` datetime NOT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='发布禁止表';
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `deploy_forbidden_rule`
--

LOCK TABLES `deploy_forbidden_rule` WRITE;
/*!40000 ALTER TABLE `deploy_forbidden_rule` DISABLE KEYS */;
/*!40000 ALTER TABLE `deploy_forbidden_rule` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `deploy_log`
--

DROP TABLE IF EXISTS `deploy_log`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
 SET character_set_client = utf8mb4 ;
CREATE TABLE `deploy_log` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `app_name` varchar(255) NOT NULL COMMENT '应用名称',
  `instance` varchar(255) DEFAULT NULL COMMENT '实例',
  `gmt_create` datetime DEFAULT NULL COMMENT '创建时间',
  `gmt_modified` datetime DEFAULT NULL COMMENT '修改时间',
  `creator_id` bigint(20) DEFAULT NULL COMMENT '创建者',
  PRIMARY KEY (`id`),
  KEY `idx_gmt_create` (`gmt_create`),
  KEY `idx_app_name` (`app_name`)
) ENGINE=InnoDB AUTO_INCREMENT=13 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `deploy_log`
--

LOCK TABLES `deploy_log` WRITE;
/*!40000 ALTER TABLE `deploy_log` DISABLE KEYS */;
INSERT INTO `deploy_log` VALUES (1,'nacos','192.168.8.44','2025-10-16 14:24:22','2025-10-16 14:24:22',NULL),(3,'mysql8-43','192.168.8.44','2025-10-16 14:30:07','2025-10-16 14:30:07',NULL),(5,'kafka3.7.2','192.168.8.44','2025-10-16 15:43:26','2025-10-16 15:43:26',NULL),(7,'kafka3.7.2','192.168.8.44','2025-10-16 15:50:28','2025-10-16 15:50:28',NULL),(9,'kafka3.7.2','192.168.8.44','2025-10-16 15:52:50','2025-10-16 15:52:50',NULL),(11,'xxljob','192.168.8.44','2025-10-16 16:58:13','2025-10-16 16:58:13',NULL);
/*!40000 ALTER TABLE `deploy_log` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `health_status`
--

DROP TABLE IF EXISTS `health_status`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
 SET character_set_client = utf8mb4 ;
CREATE TABLE `health_status` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `health_status` tinyint(4) DEFAULT NULL COMMENT '健康检查状态',
  `app_name` varchar(255) DEFAULT NULL COMMENT '应用名称',
  `instance` varchar(255) DEFAULT NULL COMMENT '实例',
  `gmt_create` datetime DEFAULT NULL COMMENT '创建时间',
  `gmt_modified` datetime DEFAULT NULL COMMENT '修改时间',
  PRIMARY KEY (`id`),
  KEY `idx_app_name` (`app_name`)
) ENGINE=InnoDB AUTO_INCREMENT=15 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `health_status`
--

LOCK TABLES `health_status` WRITE;
/*!40000 ALTER TABLE `health_status` DISABLE KEYS */;
INSERT INTO `health_status` VALUES (7,1,'nacos','192.168.8.44:18848','2025-10-16 16:57:29','2025-10-16 16:57:29'),(9,1,'kafka3.7.2','192.168.8.44:9092','2025-10-16 16:57:29','2025-10-16 16:57:29'),(11,1,'mysql8-43','192.168.8.44:3317','2025-10-16 16:57:29','2025-10-16 16:57:29'),(13,1,'xxljob','192.168.8.44:8088','2025-10-16 16:58:13','2025-10-16 16:58:21');
/*!40000 ALTER TABLE `health_status` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `line_node`
--

DROP TABLE IF EXISTS `line_node`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
 SET character_set_client = utf8mb4 ;
CREATE TABLE `line_node` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `line_id` bigint(20) NOT NULL COMMENT '业务线id',
  `node_id` bigint(20) NOT NULL COMMENT '节点id',
  `gmt_create` datetime DEFAULT NULL COMMENT '创建时间',
  `gmt_modified` datetime DEFAULT NULL COMMENT '修改时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_line_node` (`node_id`,`line_id`)
) ENGINE=InnoDB AUTO_INCREMENT=5 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `line_node`
--

LOCK TABLES `line_node` WRITE;
/*!40000 ALTER TABLE `line_node` DISABLE KEYS */;
/*!40000 ALTER TABLE `line_node` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `login_error_count`
--

DROP TABLE IF EXISTS `login_error_count`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
 SET character_set_client = utf8mb4 ;
CREATE TABLE `login_error_count` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `user_id` bigint(20) NOT NULL COMMENT '用户id',
  `count` int(11) NOT NULL DEFAULT '0' COMMENT '错误次数',
  `login_time` date NOT NULL COMMENT '登录日期',
  `gmt_create` datetime DEFAULT NULL COMMENT '创建时间',
  `gmt_modified` datetime DEFAULT NULL COMMENT '修改时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_user_id_login_time` (`user_id`,`login_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `login_error_count`
--

LOCK TABLES `login_error_count` WRITE;
/*!40000 ALTER TABLE `login_error_count` DISABLE KEYS */;
/*!40000 ALTER TABLE `login_error_count` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `node`
--

DROP TABLE IF EXISTS `node`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
 SET character_set_client = utf8mb4 ;
CREATE TABLE `node` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `node_name` varchar(36) DEFAULT NULL COMMENT '节点名称',
  `ip` varchar(32) NOT NULL COMMENT '节点ip',
  `url` varchar(256) NOT NULL COMMENT 'url地址',
  `status` tinyint(1) NOT NULL DEFAULT '0' COMMENT '节点状态',
  `container_running` int(11) NOT NULL DEFAULT '0' COMMENT '运行容器数',
  `container_paused` int(11) NOT NULL DEFAULT '0' COMMENT '容器暂停数',
  `container_stop` int(11) NOT NULL DEFAULT '0' COMMENT '容器停止数',
  `images` int(11) NOT NULL DEFAULT '0' COMMENT '镜像数',
  `kernel_version` varchar(36) DEFAULT NULL COMMENT '内核版本',
  `cpus` int(11) NOT NULL DEFAULT '0' COMMENT 'CPU数',
  `memory_total` bigint(20) NOT NULL DEFAULT '0' COMMENT '总内存数',
  `server_version` varchar(20) DEFAULT NULL COMMENT 'docker版本',
  `gmt_create` datetime DEFAULT NULL COMMENT '创建时间',
  `gmt_modified` datetime DEFAULT NULL COMMENT '修改时间',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=5 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `node`
--

LOCK TABLES `node` WRITE;
/*!40000 ALTER TABLE `node` DISABLE KEYS */;
/*!40000 ALTER TABLE `node` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `node_log`
--

DROP TABLE IF EXISTS `node_log`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
 SET character_set_client = utf8mb4 ;
CREATE TABLE `node_log` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `node_id` bigint(20) NOT NULL,
  `log` mediumtext,
  `gmt_create` datetime DEFAULT NULL,
  `gmt_modified` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_node_id` (`node_id`)
) ENGINE=InnoDB AUTO_INCREMENT=5 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `role`
--

DROP TABLE IF EXISTS `role`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
 SET character_set_client = utf8mb4 ;
CREATE TABLE `role` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `role_name` varchar(60) DEFAULT NULL,
  `gmt_create` datetime NOT NULL,
  `gmt_modified` datetime NOT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=4 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `role`
--

LOCK TABLES `role` WRITE;
/*!40000 ALTER TABLE `role` DISABLE KEYS */;
INSERT INTO `role` VALUES (1,'ADMIN','2025-10-16 14:05:15','2025-10-16 14:05:15'),(2,'RPM','2025-10-16 14:05:15','2025-10-16 14:05:15'),(3,'OPS','2025-10-16 14:05:15','2025-10-16 14:05:15');
/*!40000 ALTER TABLE `role` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `service_line`
--

DROP TABLE IF EXISTS `service_line`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
 SET character_set_client = utf8mb4 ;
CREATE TABLE `service_line` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT COMMENT 'id',
  `service_line_name` varchar(100) NOT NULL COMMENT '业务线名称',
  `gmt_create` datetime NOT NULL COMMENT '创建时间',
  `gmt_modified` datetime NOT NULL COMMENT '修改时间',
  `namespace` varchar(128) DEFAULT NULL COMMENT '命名空间',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=3 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='业务线';
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `service_line`
--

LOCK TABLES `service_line` WRITE;
/*!40000 ALTER TABLE `service_line` DISABLE KEYS */;
INSERT INTO `service_line` VALUES (1,'自定义业务线','2025-10-16 14:06:40','2025-10-16 14:06:40',NULL);
/*!40000 ALTER TABLE `service_line` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `service_line_deploy_time_config`
--

DROP TABLE IF EXISTS `service_line_deploy_time_config`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
 SET character_set_client = utf8mb4 ;
CREATE TABLE `service_line_deploy_time_config` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `line_id` bigint(20) NOT NULL COMMENT '业务线id',
  `week_day` tinyint(1) NOT NULL COMMENT '星期几',
  `from_time` time NOT NULL COMMENT '开始时间',
  `to_time` time NOT NULL COMMENT '结束时间',
  `gmt_create` datetime DEFAULT NULL COMMENT '创建时间',
  `gmt_modified` datetime DEFAULT NULL COMMENT '修改时间',
  PRIMARY KEY (`id`),
  KEY `uniq_line_id_week_day` (`line_id`,`week_day`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `service_line_deploy_time_config`
--

LOCK TABLES `service_line_deploy_time_config` WRITE;
/*!40000 ALTER TABLE `service_line_deploy_time_config` DISABLE KEYS */;
/*!40000 ALTER TABLE `service_line_deploy_time_config` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `user`
--

DROP TABLE IF EXISTS `user`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
 SET character_set_client = utf8mb4 ;
CREATE TABLE `user` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT COMMENT 'Id',
  `user_name` varchar(60) NOT NULL COMMENT '用户名',
  `real_name` varchar(60) DEFAULT NULL COMMENT '真实姓名',
  `password` varchar(20) NOT NULL COMMENT '密码',
  `gmt_create` datetime NOT NULL COMMENT '创建时间',
  `gmt_modified` datetime NOT NULL COMMENT '修改时间',
  `status` tinyint(1) NOT NULL DEFAULT '1' COMMENT '状态，1：正常，2：锁定',
  PRIMARY KEY (`id`),
  UNIQUE KEY `unq_user_name` (`user_name`)
) ENGINE=InnoDB AUTO_INCREMENT=4 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `user`
--

LOCK TABLES `user` WRITE;
/*!40000 ALTER TABLE `user` DISABLE KEYS */;
INSERT INTO `user` VALUES (1,'admin','Admin','HellHadp','2025-10-16 14:05:15','2025-10-16 14:05:15',1),(2,'rpm','RPM','HellHadp','2025-10-16 14:05:15','2025-10-16 14:05:15',1),(3,'ops','ops','HellHadp','2025-10-16 14:05:15','2025-10-16 14:05:15',1);
/*!40000 ALTER TABLE `user` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `user_role`
--

DROP TABLE IF EXISTS `user_role`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
 SET character_set_client = utf8mb4 ;
CREATE TABLE `user_role` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `user_id` bigint(20) NOT NULL,
  `role_id` bigint(20) NOT NULL,
  `gmt_modified` datetime NOT NULL,
  `gmt_create` datetime NOT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=7 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `user_role`
--

LOCK TABLES `user_role` WRITE;
/*!40000 ALTER TABLE `user_role` DISABLE KEYS */;
INSERT INTO `user_role` VALUES (1,1,1,'2025-10-16 14:05:15','2025-10-16 14:05:15'),(3,2,2,'2025-10-16 14:05:16','2025-10-16 14:05:16'),(5,3,3,'2025-10-16 14:05:16','2025-10-16 14:05:16');
/*!40000 ALTER TABLE `user_role` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `user_service_line`
--

DROP TABLE IF EXISTS `user_service_line`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
 SET character_set_client = utf8mb4 ;
CREATE TABLE `user_service_line` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `user_id` bigint(20) NOT NULL COMMENT '用户ID',
  `service_line_id` bigint(20) NOT NULL COMMENT '业务线ID',
  `gmt_create` datetime NOT NULL COMMENT '创建时间',
  `gmt_modified` datetime NOT NULL COMMENT '修改时间',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='用户业务线关系表';
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `user_service_line`
--

LOCK TABLES `user_service_line` WRITE;
/*!40000 ALTER TABLE `user_service_line` DISABLE KEYS */;
/*!40000 ALTER TABLE `user_service_line` ENABLE KEYS */;
UNLOCK TABLES;
SET @@SESSION.SQL_LOG_BIN = @MYSQLDUMP_TEMP_LOG_BIN;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2025-10-16 17:05:36
