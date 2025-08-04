#读取tag参数
BUILD_BRANCH=$1
#根据tag参数判断镜像位置
if [ "$BUILD_BRANCH" == "dev" ]; then
    PROFILE=lyzh
elif [ "$BUILD_BRANCH" == "pre" ]; then
    PROFILE=lyzh
elif [ "$BUILD_BRANCH" == "test" ]; then
    PROFILE=lyzh
else
    PROFILE=online
fi

BASEDIR=$(cd `dirname $0`; pwd)
curl -sNH "PRIVATE-TOKEN: 2Vc6m4zxuzhiswymsR27" "http://gitlab.lyzh.com/api/v4/projects/85/repository/files/cci.sh/raw?ref=master" -o ${BASEDIR}/cci.sh
cd ${BASEDIR}/../

make all
docker build -t 192.168.10.31/${PROFILE}/devops-scheduler:${BUILD_BRANCH} -f ${BASEDIR}/Dockerfile-scheduler .

source ${BASEDIR}/cci.sh
login_to_harbor
docker push 192.168.10.31/${PROFILE}/devops-scheduler:${BUILD_BRANCH}