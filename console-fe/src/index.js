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

/**
 * 入口页
 */
import React from 'react';
import ReactDOM from 'react-dom';
import { createStore, combineReducers, compose, applyMiddleware } from 'redux';
import { routerReducer } from 'react-router-redux';
import thunk from 'redux-thunk';
import { Provider, connect } from 'react-redux';
import { HashRouter, Route, Switch, Redirect } from 'react-router-dom';
import { ConfigProvider, Loading } from '@alifd/next';

import './lib';

import Layout from './layouts/MainLayout';
import { LANGUAGE_KEY, REDUX_DEVTOOLS } from './constants';

import Login from './pages/Login';
import reducers from './reducers';

import { changeLanguage } from './reducers/locale';
import './index.scss';

import PropTypes from 'prop-types';
import Welcome from './pages/Welcome/Welcome';
import WelcomePage from './pages/WelcomePage';
import UserList from './pages/UserList';
import DeployList from './pages/DeployList';
import ApproveList from './pages/ApproveList';
import LineList from './pages/LineList';
import AppList from './pages/AppList';
import RuleList from './pages/RuleList';
import TermDialog from './pages/Terminal';
import NodeList from './pages/NodeList';
import NodeContainers from './pages/NodeContainers';
import UserAppList from './pages/UserAppList';
import AppContainer from './pages/AppContainer';
import HealthList from './pages/HealthList';
import ConfigList from './pages/ConfigList';
import NodeLogDialog from './pages/NodeLogDialog';

module.hot && module.hot.accept();

if (!localStorage.getItem(LANGUAGE_KEY)) {
  localStorage.setItem(LANGUAGE_KEY, navigator.language === 'zh-CN' ? 'zh-CN' : 'en-US');
}

const reducer = combineReducers({
  ...reducers,
  routing: routerReducer,
});

const store = createStore(
  reducer,
  compose(applyMiddleware(thunk), window[REDUX_DEVTOOLS] ? window[REDUX_DEVTOOLS]() : f => f)
);

const MENU = [
  { path: '/', exact: true, render: () => <Redirect to="/welcome" /> },
  { path: '/welcome', component: (props) => <Welcome {...props} /> },
  { path: '/nodeList', component: (props) => <NodeList {...props} /> },
  { path: '/welcomePage', component: (props) => <WelcomePage {...props} /> },
  { path: '/userList', component: (props) => <UserList {...props} /> },
  { path: '/applyDeployList', component: (props) => <DeployList {...props} /> },
  { path: '/approveList', component: (props) => <ApproveList {...props} /> },
  { path: '/serviceLine', component: (props) => <LineList {...props} /> },
  { path: '/appList', component: (props) => <AppList {...props} /> },
  { path: '/userAppList', component: (props) => <UserAppList {...props} /> },
  { path: '/RuleList', component: (props) => <RuleList {...props} /> },
  { path: '/healthList', component: (props) => <HealthList {...props} /> },
  { path: '/node/:id/:nodeName', component: (props) => <NodeContainers {...props} /> },
  { path: '/appContainer/:appName', component: (props) => <AppContainer {...props} /> },
  { path: '/configList', component: (props) => <ConfigList {...props} /> },
];

@connect(state => ({ ...state.locale }), { changeLanguage })
class App extends React.Component {
  static propTypes = {
    locale: PropTypes.object,
    changeLanguage: PropTypes.func,
  };

  constructor(props) {
    super(props);
    this.state = {
      shownotice: 'none',
      noticecontent: '',
      nacosLoading: {},
    };
  }

  componentDidMount() {
    const language = localStorage.getItem(LANGUAGE_KEY);
    this.props.changeLanguage(language);
  }

  get router() {
    return (
      <HashRouter>
        <Switch>
          <Route path="/login" component={Login} />
          <Route path="/termDialog/:nodeName/:containerName/:containerId" component={TermDialog} />
          <Route path="/nodeLogDialog/:logId" component={NodeLogDialog} />
          <Layout>
            {MENU.map(item => (
              <Route key={item.path} {...item} />
            ))}
          </Layout>
        </Switch>
      </HashRouter>
    );
  }

  render() {
    const { locale } = this.props;
    return (
      <Loading
        className="nacos-loading"
        shape="flower"
        tip="loading..."
        visible={false}
        fullScreen
        {...this.state.nacosLoading}
      >
        <ConfigProvider locale={locale}>{this.router}</ConfigProvider>
      </Loading>
    );
  }
}

ReactDOM.render(
   <Provider store={store}>
     <App />
   </Provider>,
   document.getElementById('root')
);
