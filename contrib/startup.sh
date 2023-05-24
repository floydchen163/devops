#!/bin/bash

export GIN_MODE=release
BASEDIR=$(cd `dirname $0`; pwd)
exec $BASEDIR/devops