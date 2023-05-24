FROM centos:7.8.2003

RUN localedef -c -f UTF-8 -i zh_CN zh_CN.UTF-8 && \
    ln -sf /usr/share/zoneinfo/Asia/Shanghai /etc/localtime && \
    mkdir -p /devops

ADD ./build/linux/dist /devops/dist
ADD ./build/linux/devops /devops
ADD contrib/startup.sh /devops

RUN chmod a+x /devops/startup.sh
ENTRYPOINT ["/bin/bash","-c", "exec /devops/startup.sh"]
