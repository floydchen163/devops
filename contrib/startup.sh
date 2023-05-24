#!/bin/bash

export GIN_MODE=release
BASEDIR=$(cd `dirname $0`; pwd)
nohup $BASEDIR/devops 2>&1 &