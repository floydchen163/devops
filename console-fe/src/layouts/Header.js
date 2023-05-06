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
import PropTypes from 'prop-types';
import { connect } from 'react-redux';
import { ConfigProvider, Dropdown, Menu } from '@alifd/next';
import { changeLanguage } from '@/reducers/locale';

import './index.scss';

@withRouter
@connect(state => ({ ...state.locale }), { changeLanguage })
@ConfigProvider.config
class Header extends React.Component {
  static displayName = 'Header';

  static propTypes = {
    locale: PropTypes.object,
    history: PropTypes.object,
    location: PropTypes.object,
    language: PropTypes.string,
    changeLanguage: PropTypes.func,
  };

  state = { passwordResetUser: '' };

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
    return '';
  };

  render() {
    const {
      locale = {},
      language = 'en-us',
      location: { pathname },
    } = this.props;
    const { home, docs, blog, community, languageSwitchButton } = locale;
    return (
      <>
        <header className="header-container header-container-primary">
          <div className="header-body">
            {pathname !== '/login' && (
                <Dropdown trigger={<div className="logout">{this.getUsername()}</div>}>
                  <Menu>
                    <Menu.Item onClick={this.logout}>{locale.logout}</Menu.Item>
                    <Menu.Item onClick={this.changePassword}>{locale.changePassword}</Menu.Item>
                  </Menu>
                </Dropdown>
            )}
            <span className="language-switch language-switch-primary" onClick={this.switchLang}>
              {languageSwitchButton}
            </span>
          </div>
        </header>
      </>
    );
  }
}

export default Header;
