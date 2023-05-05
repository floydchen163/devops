import React from 'react';
import { connect } from 'react-redux';

import './WelcomePage.scss';
import { ConfigProvider } from '@alifd/next';

@connect(state => ({ ...state.base }))
@ConfigProvider.config
class WelcomePage extends React.Component {

    render() {
        return (<div className="welcome" style={{ textAlign: 'center', justifyContent: 'center', alignItems: 'center', lineHeight: '600px' }}>欢迎光临首页</div>);
    }
}

export default WelcomePage;
