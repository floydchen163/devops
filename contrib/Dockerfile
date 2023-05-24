FROM centos:7.8.2003

RUN yum update -y && \
    yum reinstall -y glibc-common && \
    yum install -y telnet net-tools && \
    yum clean all && \
    rm -rf /tmp/* rm -rf /var/cache/yum/* && \
    localedef -c -f UTF-8 -i zh_CN zh_CN.UTF-8 && \
    ln -sf /usr/share/zoneinfo/Asia/Shanghai /etc/localtime && \
    mkdir -p /devops

COPY ../build/linux/dist /devops/dist
COPY ../build/linux/devops /devops
COPY startup.sh /devops

RUN chmod a+x /devops/startup.sh
ENTRYPOINT ["/bin/bash","-c", "exec /devops/startup.sh"]
