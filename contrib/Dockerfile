FROM harbor.lyzhyun.com/online/centos:7.8.2003

RUN localedef -c -f UTF-8 -i zh_CN zh_CN.UTF-8 && \
    ln -sf /usr/share/zoneinfo/Asia/Shanghai /etc/localtime

ADD ./build/linux/dist /dist
ADD ./build/linux/devops /devops
ADD contrib/startup.sh /

RUN chmod a+x /startup.sh
ENTRYPOINT ["/bin/bash","-c", "/startup.sh"]
