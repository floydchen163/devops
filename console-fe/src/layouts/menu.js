import { isJsonString } from '../utils/nacosutil';

export default function(model) {
  const { token = '{}' } = localStorage;
  const { roleName } = isJsonString(token) ? JSON.parse(token).data || {} : {};

  const rpmMenu = [];

  const adminMenu = [
    {
      key: 'userList',
      url: '/userList',
    },
  ];

  let menus = [
    {
      key: 'welcome',
      url: '/welcomePage',
    },
    {
      key: 'deployments',
      url: '/deployments',
    },
    {
      key: 'applyDeploy',
      url: '/applyDeploy',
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
