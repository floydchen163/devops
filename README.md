### docker开启Remote API

docker.service开启remote api, 生成tls证书参考网上
```
#vi /usr/lib/systemd/system/docker.service

[Service]
Type=notify
EnvironmentFile=-/etc/sysconfig/docker
ExecStart=/usr/bin/dockerd \
  --tlsverify \
  --tlscacert=/etc/docker/ca.pem \
  --tlscert=/etc/docker/server-cert.pem \
  --tlskey=/etc/docker/server-key.pem \
  -H tcp://0.0.0.0:2375
```

然后重启docker服务
```
systemctl start docker
```

### 本应用部署
1、拷贝本应用的bootstrap.yml和certs里的证书到部署机器目录，如果需要变更配置请修改配置，按照下列目录
```azure
devops
----bootstrap.yml
----certs
------ca.pem        docker的ca证书
------cert.pem      docker的秘钥
------key.pem       docker的公钥
------harbor.crt    公司harbor仓库的秘钥
------harbor-ca.crt 公司harbor的ca证书
------harbor.key    公司harbor的公钥
```

然后docker启动
```azure
docker run \
  --name docker-devops \
  -p 1818:${服务端口} \
  -v ${配置目录}/devops/bootstrap.yml:/bootstrap.yml \
  -v ${配置目录}/devops/certs:/certs \
  -v ${配置目录}/devops/logs:/log \
  -d 192.168.10.31/online/devops:1.0.0.5_docker
```
服务端口：docker服务内部端口

配置目录: 你配置和证书的根目录

