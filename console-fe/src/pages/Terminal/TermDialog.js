import { Terminal } from 'xterm';
import { FitAddon } from 'xterm-addon-fit';
import { WebLinksAddon } from 'xterm-addon-web-links';
import 'xterm/css/xterm.css';
import { ConfigProvider } from '@alifd/next';
import React from 'react';
import { goLogin } from '../../globalLib';
import Base64 from 'base64-js';

@ConfigProvider.config
class TermDialog extends React.Component {

    static displayName = 'TermDialog';

    constructor(props) {
        super(props);
        this.containerName = props.match.params.containerName;
        this.nodeName = props.match.params.nodeName;
        this.containerId = props.match.params.containerId;
        this.xterm = new Terminal({
            fontFamily: 'Menlo, Monaco, "Courier New", monospace',
            fontWeight: 400,
            fontSize: 14,
            rows: 32,
            rendererType: 'canvas',
            cursorStyle: 'underline',
            cursorBlink: true,
            theme: {
                foreground: '#88ff88',
                cursor: 'gray'
            },
            windowsMode: true
        });
        this.terminalContainerRef = null;
    }

    componentDidMount() {
        this.initTerminal();
    }

    componentWillMount() {
        if (this.socket) {
            this.socket.close();
        }
    }

    initTerminal = () => {
        this.connect(); // 连接websocket
        this.fitAddon = new FitAddon();
        this.xterm.loadAddon(this.fitAddon);
        this.fitAddon.fit();
        this.xterm.open(this.terminalContainerRef);
        this.xterm.onData(data => {
            let dataWrapper = this.str2base64(data);
            if (dataWrapper === '\r') {
                dataWrapper = '\n';
            } else if (dataWrapper === '\u0003') {
                dataWrapper += '\n';
            }
            this.socket.send(dataWrapper);
        });

        // this.xterm.onResize(({ cols, rows }) => {
        //     console.info(JSON.stringify({ resize: [cols, rows] }));
        // });
        window.onresize = () => this.fitAddon.fit();
    }

    connect = () => {
        // let url = `ws://127.0.0.1:8080/ops/shell/${this.containerId}`;
        let hostName = window.location.host;
        let prefix = hostName.indexOf('lyzhyun.com') !== -1 ? 'wss' : 'ws';
        // 动态获取基础路径
        let basePath = '';
        const currentPath = window.location.pathname;

        // 如果当前路径包含/devops，则提取基础路径
        if (currentPath.includes('/devops')) {
            const pathSegments = currentPath.split('/');
            if (pathSegments.length > 1 && pathSegments[1] === 'devops') {
                basePath = '/devops';
            }
        }

        let url = `${prefix}://${window.location.host}${basePath}/ops/shell/${this.containerId}`;
        let token = {};
        let tokenStr = localStorage.getItem('token');
        if (tokenStr === undefined || tokenStr == null) {
            goLogin();
            return;
        }
        try {
            token = JSON.parse(tokenStr);
        } catch (e) {
            console.log(e);
            goLogin();
            return;
        }

        let Authorization = encodeURIComponent(token.data.Authorization);
        this.socket = new WebSocket(url, Authorization);
        this.socket.binaryType = 'arraybuffer';
        this.socket.onopen = this.onConnectionOpen.bind(this);
        this.socket.onmessage = this.onConnectionMessage.bind(this);
        this.socket.onclose = this.onConnectionClose.bind(this);
    }

    onConnectionOpen() {
        this.xterm.loadAddon(new WebLinksAddon());
        this.xterm.focus();
        this.fitAddon.fit();
    }

    onConnectionClose(evt) {
        this.xterm.writeln('Connection closed');
    }

    str2base64 = (str) => {
        // return Base64.encode(str);
        const bytes = new TextEncoder().encode(str);
        return Base64.fromByteArray(bytes);
    }


    onConnectionMessage(evt) {
        try {
            let d = evt.data;
            if (typeof d === 'string') {
                this.xterm.write(d);
            }
        } catch (e) {
            console.error(e);
            console.log('parse json error.', evt.data);
        }
    }

    render() {
        let nodeName = this.nodeName;
        let containerName = this.containerName;
        return (
            <div>
                <div style={{ width: '100%', height: '100vh', background: '#000' }}>
                    <div style={{ background: '#cecece', height: '32px', lineHeight: '32px', fontSize: '14px', paddingLeft: '10px' }}>
                        <div>节点名称:{nodeName} 容器名：{containerName}</div>
                    </div>
                    <div style={{ paddingLeft: '10px', paddingTop: '10px' }} ref={ref => this.terminalContainerRef = ref} />
                </div>
            </div>
        );
    }
}

export default TermDialog;