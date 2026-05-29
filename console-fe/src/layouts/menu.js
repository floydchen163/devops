import { isJsonString } from '../utils/nacosutil';

export default function(model) {
  const { token = '{}' } = localStorage;
  const { roleName } = isJsonString(token) ? JSON.parse(token).data || {} : {};

  const rpmMenu = [
    {
      key: 'approveList',
      url: '/approveList',
      icon: 'select',
    },
  ];

  const adminMenu = [
    {
      key: 'approveList',
      url: '/approveList',
      icon: 'select',
    },
    {
      key: 'ruleList',
      url: '/ruleList',
      icon: 'warning',
    },
    {
      key: 'userList',
      url: '/userList',
      icon: 'account',
    },
    {
      key: 'serviceLine',
      url: '/serviceLine',
      icon: 'set',
    },
    {
      key: 'configList',
      url: '/configList',
      icon: 'edit',
    },
    {
      key: 'appList',
      url: '/appList',
      icon: 'picture',
    },
    {
      key: 'nodeList',
      url: '/nodeList',
      icon: 'switch',
    },
    {
      key: 'healthList',
      url: '/healthList',
      icon: 'success',
    },
  ];

  let menus = [
    {
      key: 'welcome',
      url: '/welcomePage',
      icon: 'clock',
    },
    {
      key: 'userAppList',
      url: '/userAppList',
      icon: 'favorites-filling',
    },
    {
      key: 'applyDeployList',
      url: '/applyDeployList',
      icon: 'upload',
    },
  ];

  if (roleName === 'RPM') {
    if (rpmMenu.length > 0) {
      rpmMenu.forEach(item => {
        menus.push(item);
      });
    }
  }

  if (roleName === 'ADMIN') {
    if (adminMenu.length > 0) {
      adminMenu.forEach(item => {
        menus.push(item);
      });
    }
  }

  return menus.filter(item => item);
}
