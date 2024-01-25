import React from 'react';

import { request } from '../../globalLib';
import {
    ConfigProvider,
    Dialog,
    Form,
    Grid,
    Loading,
    Table
} from '@alifd/next';
import PropTypes from 'prop-types';
import LogDialog from '../LogDialog';
import CodeMirrorDialog from '../CodeMirrorDialog';
import { isJsonString } from '../../utils/nacosutil';

const FormItem = Form.Item;
const { Row, Col } = Grid;
const { Column } = Table;
const { token = '{}' } = localStorage;
const { roleName } = isJsonString(token) ? JSON.parse(token).data || {} : {};

@ConfigProvider.config
class AppContainer extends React.Component {

    static displayName = 'AppContainer';

    static propTypes = {
        locale: PropTypes.object,
    };

    constructor(props) {
        super(props);
        this.state = {
            loading: true,
            total: 0,
            pageSize: 100,
            currentPage: 1,
            dataSource: [],
            refresh: true,
        };
        this.logDialog = React.createRef();
        this.codeDialog = React.createRef();
    }

    componentDidMount() {
        this.queryContainers();
        this.timer = setInterval(() => {
            this.queryContainers();
        }, 3000);
    }

    componentWillUnmount() {
        if (this.timer != null) {
            clearInterval(this.timer);
        }
    }

    inspectContainer = (record) => {
        let app = {};
        let id = record.containerId;
        app.url = 'ops/container/inspect?id=' + id;
        app.mode = 'text/json';
        this.codeDialog.current.getInstance().show(app);
    }

    openTerm = (record) => {
        const nodeName = record.ip;
        let containerName = record.containerName;
        let containerId = record.containerId;
        window.open('#/termDialog/' + nodeName + '/' + containerName + '/' + containerId, '_blank', 'toolbar=no,location=no,directories=no,menubar=no,scrollbars=no,resizable=no,status=no,width=800,height=600');
    }

    restartContainer = (record, wait) => {
        let id = record.containerId;
        const { restartContainerPrompt, restartContentPrompt, directRestartLabel } = this.props.locale;
        const params = [
            `id=${id}`,
            `wait=${wait}`,
        ];

        let content = '';
        if (wait) {
            content = restartContentPrompt + record.containerName;
        } else {
            content = directRestartLabel + ',' + restartContentPrompt + record.containerName;
        }

        Dialog.confirm({
            title: restartContainerPrompt,
            content,
            onOk: () => {
                this.setState({
                    loading: true,
                    refresh: false,
                });
                request({
                    method: 'GET',
                    url: `ops/container/restart?${params.join('&')}`,
                    success: res => {
                        this.setState({
                            loading: false,
                            refresh: true,
                        });
                        if (!res.success) {
                            Dialog.error({
                                title: '错误提示',
                                content: res.msg,
                            });
                            return;
                        }
                        this.queryContainers();
                    },

                    error: res => {
                        this.setState({
                            loading: false,
                            refresh: true,
                        });
                        Dialog.error({
                            title: '错误提示',
                            content: res.msg,
                        });
                    }
                });
            }
        });
    }

    logContainer = (record) => {
        let info = {};
        let id = record.containerId;
        let url = 'ops/container/logs?id=' + id;
        info.url = url;
        info.name = record.containerName;
        this.logDialog.current.getInstance().show(info);
    }

    queryContainers = () => {
        const appName = this.props.match.params.appName;
        const { refresh } = this.state;
        if (!refresh) {
            return;
        }

        let url = 'ops/app/containers?appName=' + appName;
        request({
            url,
            method: 'GET',
            success: (res) => {
                if (!res.success) {
                    this.setState({
                        loading: false,
                    });
                    return;
                }

                let pageData = res.data;
                this.setState({
                    dataSource: pageData,
                    total: pageData.length,
                    loading: false,
                });
            },
            error: (res) => {
                this.setState({
                    dataSource: [],
                    total: 0,
                    currentPage: 1,
                });
            },
        });
    }

    render() {
        const { locale } = this.props;
        const {
            pubNoData,
            containerNameLabel,
            containerImageLabel,
            containerIdLabel,
            imageVersionLabel,
            containerPortsLabel,
            containerMountLabel,
            containerStatusLabel,
            operation,
            containerLogLabel,
            containerInspectLabel,
            containerRestartCmd,
            ipLabel,
            containerTerm,
            directRestart,
        } = locale;

        const appName = this.props.match.params.appName;

        let permission = (roleName === 'RPM' || roleName === 'ADMIN');

        return (
            <div className="main-container">
                <Loading shape="flower" style={{ position: 'relative', width: '100%', }} visible={this.state.loading} tip="Loading..." color="#333">
                    <h3 className="page-title">
                        <span className="title-item">{appName}</span>
                    </h3>
                    <Row style={{ padding: 0 }}>
                        <Col span="24" style={{ padding: 0 }}>
                            <Table
                              dataSource={this.state.dataSource}
                              locale={{ empty: pubNoData }}
                            >
                                <Column
                                  title={containerIdLabel}
                                  cell={(value, index, record) => {
                                        let id = record.containerId;
                                        let shortId = id.substring(0, 12);
                                        return (
                                            <div>{shortId}</div>
                                        );
                                  }
                                }
                                />
                                <Column title={containerNameLabel} dataIndex="containerName" />
                                <Column title={ipLabel} dataIndex="ip" />
                                <Column
                                  title={containerImageLabel}
                                  cell={(value, index, record) => {
                                        let image = record.containerImage;
                                        return (
                                            <div>{image}</div>
                                        );
                                  }
                                }
                                />
                                <Column title={imageVersionLabel} dataIndex="imageVersion" />
                                <Column
                                  title={containerPortsLabel}
                                  cell={(value, index, record) => {
                                        let ports = record.ports;
                                        return (
                                            <div style={{ whiteSpace: 'pre' }}>{ports}</div>
                                        );
                                  }
                                }
                                />
                                <Column
                                  title={containerMountLabel}
                                  cell={(value, index, record) => {
                                        let mount = record.mount;
                                        let codes = mount.split(/[(\r\n)\r\n]+/);
                                        let codeEles = [];
                                        codes.forEach(item => {
                                            let a = item;
                                            if (a.length > 40) {
                                                a = a.substring(0, 40) + '...';
                                            }
                                            codeEles.push(<div key={a} title={item}>{a}</div>);
                                        });
                                        return (
                                            <div>{codeEles}</div>
                                        );
                                    }
                                    }
                                />
                                <Column title={containerStatusLabel} dataIndex="statusInfo" />
                                <Column
                                  title={operation}
                                  align="center"
                                  cell={(value, index, record) => {
                                        let status = record.status;
                                        let eles = [];
                                        // 运行
                                        let key = record.containerId;
                                        let locked = record.recordLock;
                                        // 运行 重启
                                        if (status == 3 || status == 2) {
                                            eles.push(
                                                <a key={key + '-view'} onClick={() => this.inspectContainer(record)} style={{ marginRight: 5 }}>
                                                    {containerInspectLabel}
                                                </a>
                                            );
                                            if (locked) {
                                                eles.push(
                                                    <a key={key + '-log'} onClick={() => this.logContainer(record)} style={{ marginRight: 5 }}>
                                                        {containerLogLabel}
                                                    </a>
                                                );

                                                if (permission) {
                                                    eles.push(
                                                        <span key={key + '-term'} style={{ marginRight: 5 }}>
                                                            {containerTerm}
                                                        </span>
                                                    );
                                                    eles.push(
                                                        <span key={key + '-restart'} style={{ marginRight: 5 }}>
                                                            {containerRestartCmd}
                                                        </span>
                                                    );
                                                    eles.push(
                                                        <span key={key + '-directrestart'} style={{ marginRight: 5 }}>
                                                            {directRestart}
                                                        </span>
                                                    );
                                                }
                                            } else {
                                                eles.push(
                                                    <a key={key + '-log'} onClick={() => this.logContainer(record)} style={{ marginRight: 5 }}>
                                                        {containerLogLabel}
                                                    </a>
                                                );
                                                if (permission) {
                                                    eles.push(
                                                        <a onClick={() => this.openTerm(record)} key={key + '-term'} style={{ marginRight: 5 }}>
                                                            {containerTerm}
                                                        </a>
                                                    );
                                                    eles.push(
                                                        <a key={key + '-restart'} onClick={() => this.restartContainer(record, true)} style={{ marginRight: 5 }}>
                                                            {containerRestartCmd}
                                                        </a>
                                                    );
                                                    eles.push(
                                                        <a key={key + '-directrestart'} onClick={() => this.restartContainer(record, false)} style={{ marginRight: 5 }}>
                                                            {directRestart}
                                                        </a>
                                                    );
                                                }
                                            }
                                        } else if (status == 1 || status == 5 || status == 6) {
                                            eles.push(
                                                <a key={key + '-view'} onClick={() => this.inspectContainer(record)} style={{ marginRight: 5 }}>
                                                    {containerInspectLabel}
                                                </a>
                                            );
                                            eles.push(
                                                <a key={key + '-log'} onClick={() => this.logContainer(record)} style={{ marginRight: 5 }}>
                                                    {containerLogLabel}
                                                </a>
                                            );

                                            if (permission) {
                                                eles.push(
                                                    <a key={key + '-restart'} onClick={() => this.restartContainer(record, true)} style={{ marginRight: 5 }}>
                                                        {containerRestartCmd}
                                                    </a>
                                                );
                                                eles.push(
                                                    <a key={key + '-directrestart'} onClick={() => this.restartContainer(record, false)} style={{ marginRight: 5 }}>
                                                        {directRestart}
                                                    </a>
                                                );
                                            }
                                        } else if (status == 7) {
                                            eles.push(
                                                <a key={key + '-log'} onClick={() => this.logContainer(record)} style={{ marginRight: 5 }}>
                                                    {containerLogLabel}
                                                </a>
                                            );
                                        } else {
                                            eles.push(
                                                <span key={key + '-log'} style={{ marginRight: 5 }}>
                                                  {containerLogLabel}
                                                </span>
                                            );
                                        }

                                        return (
                                            <div>
                                                {eles}
                                            </div>
                                        );
                                  }
                                }
                                />
                            </Table>
                        </Col>
                    </Row>
                </Loading>
                <LogDialog
                  ref={this.logDialog}
                  openLoading={() => this.openLoading()}
                  closeLoading={() => this.closeLoading()}
                />
                <CodeMirrorDialog ref={this.codeDialog} />
            </div>
        );
    }
}

export default AppContainer;