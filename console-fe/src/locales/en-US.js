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
    home: 'HOME',
    docs: 'DOCS',
    blog: 'BLOG',
    community: 'COMMUNITY',
    languageSwitchButton: '中',
    logout: 'logout',
    changePassword: 'modify password',
    passwordRequired: 'password should not be empty',
    usernameRequired: 'username should not be empty',
  },
  Login: {
    login: 'Login',
    submit: 'Submit',
    pleaseInputUsername: 'Please input username',
    pleaseInputPassword: 'Please input password',
    invalidUsernameOrPassword: 'invalid username or password',
  },
  MainLayout: {
    operation: 'Operation',
    doesNotExist: 'The page you visit does not exist',
    welcome: 'Welcome',
    userList: 'User List',
    deployments: 'Deployments',
    applyDeploy: 'Apply Deploy'
  },
  UserList: {
    userManager: 'User Manager',
    userNameLabel: 'User Name:',
    userNamePlaceholder: 'Please input user name',
    query: 'Search',
    pubNoData: 'No Data',
    columnUserName: 'User Name',
    columnRealName: 'Nick Name',
    columnRoleName: 'Role Name',
    columnCreateTime: 'Create Time',
    create: 'Create',
    operation: 'Operation',
    deleteLabel: 'Delete',
    deletePrompt: 'User Delete',
    deleteConfirm: 'You Confirm Delete ',
    editLabel: 'Edit',
  },
  EditUserDialog: {
    createUser: 'Create User',
    modifyUser: 'Modify User',
    roleLabel: 'Role',
    userNameLabel: 'User Name',
    userNamePlaceholder: 'Please Input User Name',
    realNameLabel: 'Nick Name',
    realNamePlaceholder: 'Please Input Nick Name',
    passwordLabel: 'Password',
    passwordPlaceholder: 'Please Input Password',
  },
  Deployments: {
    payload: 'Payload',
    appLabel: 'App:',
    appPlaceholder: 'Please Input App Name',
    query: 'Search',
    create: 'Apply Deploy',
    columnAppName: 'App',
    columnStatus: 'Status',
    columnUpdate: 'Update Time',
    operation: 'Operation',
    viewApp: 'View',
    restartApp: 'Restart',
    restartPrompt: 'Restart Confirm',
    restartContent: 'You Confirm Restart App：',
    errorPrompt: 'Error',
    scaleApp: 'Scaling'
  },
  ScaleAppDialog: {
    helpTip: 'Scaling App',
    appLabel: 'App Name',
    replicasLabel: 'Instance Number',
    replicasPlaceholder: 'Please Input Instance Number',
  },
  ApplyDeployDialog: {
    helpTip: 'Apply Deploy',
    appLabel: 'App Name',
    appVersionLabel: 'Image Version',
    deployDescLabel: 'Deploy Desc',
    replicasLabel: 'Replicas',
    descPlaceHolder: 'Please Input Deploy Describe',
  },
};

export default I18N_CONF;
