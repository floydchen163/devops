/*
 * Copyright 1999-2018 Alibaba Group Holding Ltd.
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *      http://www.apache.org/licenses/LICENSE-2.0
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

const I18N_CONF = {
  Header: {
    home: '首页',
    docs: '文档',
    blog: '博客',
    community: '社区',
    languageSwitchButton: 'En',
    logout: '登出',
    changePassword: '修改密码',
  },
  Login: {
    login: '登录',
    submit: '提交',
    pleaseInputUsername: '请输入用户名',
    pleaseInputPassword: '请输入密码',
    invalidUsernameOrPassword: '用户名或密码错误',
    passwordRequired: '密码不能为空',
    usernameRequired: '用户名不能为空',
  },
  MainLayout: {
    operation: '运维平台',
    doesNotExist: '您访问的页面不存在',
    welcome: '首页',
    userList: '用户列表',
    deployments: '负载列表',
    applyDeploy: '发布单',
  },
  UserList: {
    userManager: '用户管理',
    userNameLabel: '用户名:',
    userNamePlaceholder: '请输入用户名称',
    query: '搜索',
    pubNoData: '暂无数据',
    columnUserName: '用户名',
    columnRealName: '昵称',
    columnRoleName: '角色',
    columnCreateTime: '创建时间',
    create: '创建',
    operation: '操作',
    deleteLabel: '删除',
    deletePrompt: '用户删除',
    deleteConfirm: '你确认删除 ',
    editLabel: '编辑',
  },
  EditUserDialog: {
    createUser: '创建用户',
    modifyUser: '修改用户',
    roleLabel: '角色',
    userNameLabel: '用户名称',
    userNamePlaceholder: '请输入用户名称',
    realNameLabel: '用户昵称',
    realNamePlaceholder: '请输入用户昵称',
    passwordLabel: '密码',
    passwordPlaceholder: '请输入密码',
  },
  Deployments: {
    payload: '工作负载',
    appLabel: '应用名:',
    appPlaceholder: '请输入应用名称',
    query: '搜索',
    create: '申请发布',
    columnAppName: '应用名',
    columnStatus: '状态',
    columnUpdate: '更新时间',
    pubNoData: '暂无数据',
    operation: '操作',
    viewApp: '查看',
    restartApp: '重启',
    restartPrompt: '重启确认',
    restartContent: '您确认重启应用：',
    errorPrompt: '错误提示',
    scaleApp: '扩缩',
  },
  ScaleAppDialog: {
    helpTip: '扩缩应用',
    appLabel: '应用名',
    replicasLabel: '实例数',
    replicasPlaceholder: '请输入实例数',
  },
  ApplyDeployDialog: {
    helpTip: '申请发布',
    appLabel: '应用名',
    appVersionLabel: '镜像版本',
    deployDescLabel: '发布描述',
    replicasLabel: '实例数',
    descPlaceHolder: '请输入发布单描述',
  },
};

export default I18N_CONF;
