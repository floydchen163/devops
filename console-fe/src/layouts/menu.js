import { isJsonString } from '../utils/nacosutil';

export default function(model) {
  const { token = '{}' } = localStorage;
  const { roleName } = isJsonString(token) ? JSON.parse(token).data || {} : {};

  const rpmMenu = [
    {
      key: 'approveList',
      url: '/approveList',
    }
  ];

  const adminMenu = [
    {
      key: 'approveList',
      url: '/approveList',
    },
    {
      key: 'ruleList',
      url: '/ruleList',
    },
    {
      key: 'userList',
      url: '/userList',
    },
    {
      key: 'serviceLine',
      url: '/serviceLine',
    },
    {
      key: 'appList',
      url: '/appList',
    },
    {
      key: 'nodeList',
      url: '/nodeList',
    },
    {
      key: 'healthList',
      url: '/healthList',
    },
    {
      key: 'configList',
      url: '/configList',
    },
  ];

  let menus = [
    {
      key: 'welcome',
      url: '/welcomePage',
    },
    {
      key: 'userAppList',
      url: '/userAppList',
    },
    {
      key: 'applyDeployList',
      url: '/applyDeployList',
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
