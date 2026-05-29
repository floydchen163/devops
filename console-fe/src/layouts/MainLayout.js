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

import React from 'react';
import { withRouter } from 'react-router-dom';
import { connect } from 'react-redux';
import PropTypes from 'prop-types';
import { ConfigProvider, Icon, Menu, Dropdown } from '@alifd/next';
import { changeLanguage } from '@/reducers/locale';
import { getState } from '../reducers/base';
import getMenuData from './menu';
import PasswordReset from '../pages/UserList/PasswordReset';
import { request, goLogin } from '../globalLib';

import './index.scss';

const { SubMenu, Item } = Menu;

@withRouter
@connect(
  state => ({ ...state.locale, ...state.base }),
  { getState, changeLanguage }
)
@ConfigProvider.config
class MainLayout extends React.Component {
  static displayName = 'MainLayout';

  static propTypes = {
    locale: PropTypes.object,
    location: PropTypes.object,
    history: PropTypes.object,
    version: PropTypes.any,
    getState: PropTypes.func,
    functionMode: PropTypes.string,
    changeLanguage: PropTypes.func,
    language: PropTypes.string,
    children: PropTypes.array,
  };

  constructor(props) {
    super(props);
    this.state = {
      collapsed: true,
      passwordResetUser: '',
    };
  }

  componentDidMount() {
    this.props.getState();
  }

  toggleCollapse = () => {
    this.setState(prevState => ({ collapsed: !prevState.collapsed }));
  };

  goBack() {
    this.props.history.goBack();
  }

  navTo(url) {
    const { search } = this.props.location;
    this.props.history.push([url, search].join(''));
  }

  isCurrentPath(url) {
    const { location } = this.props;
    return url === location.pathname ? 'current-path' : undefined;
  }

  defaultOpenKeys() {
    const MenuData = getMenuData(this.props.functionMode);
    for (let i = 0, len = MenuData.length; i < len; i++) {
      const { children } = MenuData[i];
      if (children && children.filter(({ url }) => url === this.props.location.pathname).length) {
        return String(i);
      }
    }
  }

  isShowGoBack() {
    const urls = [];
    const MenuData = getMenuData(this.props.functionMode);
    MenuData.forEach(item => {
      if (item.url) {
        urls.push(item.url);
      }
      if (item.children) {
        item.children.forEach(({ url }) => urls.push(url));
      }
    });
    return !urls.includes(this.props.location.pathname);
  }

  getUsername = () => {
    const token = window.localStorage.getItem('token');
    if (token) {
      try {
        const authJson = JSON.parse(token);
        const auth = authJson.data.Authorization;
        const base64 = auth.replace('-', '+').replace('_', '/').replace('Basic ', '');
        let userPassword = window.atob(base64);
        return userPassword.split(':')[0];
      } catch (e) {
        delete localStorage.token;
        location.reload();
      }
    }
    return '游客';
  };

  switchLang = () => {
    const { language = 'en-US', changeLanguage } = this.props;
    const currentLanguage = language === 'en-US' ? 'zh-CN' : 'en-US';
    changeLanguage(currentLanguage);
  };

  logout = () => {
    window.localStorage.clear();
    this.props.history.push('/login');
  };

  changePassword = () => {
    this.setState({
      passwordResetUser: this.getUsername(),
    });
  };

  getPageTitle() {
    const { locale = {} } = this.props;
    const { pathname } = this.props.location;
    const MenuData = getMenuData(this.props.functionMode);
    for (const item of MenuData) {
      if (item.url === pathname) {
        return locale[item.key] || item.key;
      }
      if (item.children) {
        for (const child of item.children) {
          if (child.url === pathname) {
            return locale[child.key] || child.key;
          }
        }
      }
    }
    return locale.operation || 'Ops Platform';
  }

  renderPageHeader() {
    const { locale = {} } = this.props;
    const username = this.getUsername();
    const initial = username.charAt(0).toUpperCase();
    const title = this.getPageTitle();
    const token = window.localStorage.getItem('token');

    return (
      <div className="page-header">
        <span className="page-header-title">{title}</span>
        <div className="page-header-user">
          <Dropdown
            trigger={
              <div className="header-user-info">
                <div className="header-user-avatar">{initial}</div>
                <span className="header-user-name">{username}</span>
              </div>
            }
          >
            <Menu>
              <Menu.Item onClick={this.switchLang}>
                <Icon type="set" size="small" /> {locale.languageSwitchButton || 'En'}
              </Menu.Item>
              {token ? (
                <Menu.Item onClick={this.changePassword}>
                  <Icon type="edit" size="small" /> {locale.changePassword || 'Change Password'}
                </Menu.Item>
              ) : null}
              {token ? (
                <Menu.Item onClick={this.logout}>
                  <Icon type="account" size="small" /> {locale.logout || '登出'}
                </Menu.Item>
              ) : (
                <Menu.Item onClick={() => this.props.history.push('/login')}>
                  <Icon type="account" size="small" /> {locale.login}
                </Menu.Item>
              )}
            </Menu>
          </Dropdown>
        </div>
      </div>
    );
  }

  passwordReset = (user) => {
    request({
      url: 'ops/user/changePassword',
      data: user,
      method: 'POST',
      dataType: 'json',
      success: (res) => {
        if (!res.success) {
          this.setState({ passwordResetUser: undefined });
          return;
        }
        goLogin();
      },
      error: (res) => {
        // handled by request interceptor
      },
    });
  };

  render() {
    const { locale = {}, version, functionMode } = this.props;
    const { collapsed } = this.state;
    const MenuData = getMenuData(functionMode);
    return (
      <>
        <div className="main-container app-main">
          <div className={`left-panel${collapsed ? ' collapsed' : ''}`}>
            {this.isShowGoBack() ? (
              <div className="go-back" onClick={() => this.goBack()}>
                <Icon type="arrow-left" />
              </div>
            ) : (
              <>
                <div className="nav-title">
                  {!collapsed && (
                    <span className="nav-title-text">
                      {locale.operation}
                    </span>
                  )}
                  <div className="collapse-btn" onClick={this.toggleCollapse}>
                    <Icon type={collapsed ? 'arrow-right' : 'arrow-left'} size="small" />
                  </div>
                </div>
                <Menu
                  key={collapsed ? 'collapsed' : 'expanded'}
                  defaultOpenKeys={this.defaultOpenKeys()}
                  className={`nav-menu${collapsed ? ' collapsed' : ''}`}
                  openMode="single"
                >
                  {MenuData.map((subMenu, idx) => {
                    if (subMenu.children) {
                      return (
                        <SubMenu
                          key={String(idx)}
                          label={
                            <span>
                              {subMenu.icon && <Icon type={subMenu.icon} />}
                              {locale[subMenu.key]}
                            </span>
                          }
                        >
                          {subMenu.children.map((item, i) => (
                            <Item
                              key={[idx, i].join('-')}
                              data-title={locale[item.key]}
                              onClick={() => this.navTo(item.url)}
                              className={this.isCurrentPath(item.url)}
                            >
                              {item.icon && <Icon type={item.icon} />}
                              {locale[item.key]}
                            </Item>
                          ))}
                        </SubMenu>
                      );
                    }
                    return (
                      <Item
                        key={idx}
                        title={locale[subMenu.key]}
                        className={['first-menu', this.isCurrentPath(subMenu.url)]
                          .filter(c => c)
                          .join(' ')}
                        onClick={() => this.navTo(subMenu.url)}
                      >
                        {subMenu.icon && <Icon type={subMenu.icon} />}
                        {locale[subMenu.key]}
                      </Item>
                    );
                  })}
                </Menu>
              </>
            )}
          </div>
          <div className="right-panel">
            <div className="right-panel-content">
              {this.renderPageHeader()}
              {this.props.children ? this.props.children : ''}
            </div>
            <div className="copyright-footer">Copyright © 2024-2026 LYZH, All Rights Reserved. Version:{version} </div>
          </div>
        </div>
        <PasswordReset
          username={this.state.passwordResetUser}
          onOk={user => this.passwordReset(user)}
          onCancel={() => this.setState({ passwordResetUser: undefined })}
        />
      </>
    );
  }
}

export default MainLayout;
