import React from 'react';

import { request } from '../../globalLib';

import {
    Grid,
    Loading,
    Table,
    ConfigProvider,
    Dialog,
    Form,
    Input,
    Button,
} from '@alifd/next';
import PropTypes from 'prop-types';

import LogDialog from '../LogDialog';
import NodeDeployDialog from '../NodeDeployDialog';
import CodeMirrorDialog from '../CodeMirrorDialog';
import './NodeContainers.scss';

const FormItem = Form.Item;
const { Row, Col } = Grid;
const { Column } = Table;

@ConfigProvider.config
class NodeContainers extends React.Component {

    static displayName = 'NodeContainers';

    static propTypes = {
        locale: PropTypes.object,
    };

    constructor(props) {
        super(props);
        this.state = {
            nameInput: '',
            loading: true,
            total: 0,
            pageSize: 100,
            currentPage: 1,
            dataSource: [],
            refresh: true,
        };
        this.logDialog = React.createRef();
        this.deployDialog = React.createRef();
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

    queryContainers = () => {
        const nodeId = this.props.match.params.id;
        const { refresh, nameInput } = this.state;
        if (!refresh) {
            return;
        }

        let data = {};
        data.id = nodeId;
        data.name = nameInput;

        request({
            url: 'ops/container/list',
            method: 'GET',
            data,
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

    // 停止容器
    stopContainer = (record) => {
        let id = record.containerId;
        const { stopContainerPrompt, stopContentPrompt } = this.props.locale;
        const params = [
            `id=${id}`,
        ];

        Dialog.confirm({
            title: stopContainerPrompt,
            content: stopContentPrompt + record.containerName,
            onOk: () => {
                this.setState({
                    loading: true,
                    refresh: false,
                });
                request({
                    method: 'GET',
                    url: `ops/container/stop?${params.join('&')}`,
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
                            nameInput: '',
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

    // 启动容器
    startContainer = (record) => {
        let id = record.containerId;
        const { startContainerPrompt, contentPrompt } = this.props.locale;
        const params = [
            `id=${id}`,
        ];
        Dialog.confirm({
            title: startContainerPrompt,
            content: contentPrompt + record.containerName,

            onOk: () => {
                this.setState({
                    loading: true,
                    refresh: false,
                });
                request({
                    method: 'GET',
                    url: `ops/container/start?${params.join('&')}`,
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

    // 删除容器
    removeContainer = (record) => {
        let id = record.containerId;
        const { removeContainerPrompt, removeContentPrompt } = this.props.locale;
        const params = [
            `id=${id}`,
        ];
        Dialog.confirm({
            title: removeContainerPrompt,
            content: removeContentPrompt + record.containerName,

            onOk: () => {
                this.setState({
                    loading: true,
                    refresh: false,
                });
                request({
                    method: 'GET',
                    url: `ops/container/remove?${params.join('&')}`,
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

    restartContainer = (record) => {
        let id = record.containerId;
        const { restartContainerPrompt, restartContentPrompt } = this.props.locale;
        const params = [
            `id=${id}`,
        ];

        Dialog.confirm({
            title: restartContainerPrompt,
            content: restartContentPrompt + record.containerName,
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

    openDeployDialog = () => {
        const nodeId = this.props.match.params.id;
        let deployInfo = {};
        deployInfo.nodeId = parseInt(nodeId);
        this.deployDialog.current.getInstance().show(deployInfo);
    }

    openNodeLogDialog = () => {
        const nodeId = this.props.match.params.id;
        const nodeName = this.props.match.params.nodeName;
        let info = {};
        let url = 'ops/node/log?nodeId=' + nodeId;
        info.url = url;
        info.name = nodeName;
        this.logDialog.current.getInstance().show(info);
    }

    openTerm = (record) => {
        const nodeName = this.props.match.params.nodeName;
        let containerName = record.containerName;
        let containerId = record.containerId;
        window.open('#/termDialog/' + nodeName + '/' + containerName + '/' + containerId, '_blank', 'toolbar=no,location=no,directories=no,menubar=no,scrollbars=no,resizable=no,status=no,width=800,height=600');
    }

    render() {
        const { nameInput } = this.state;
        const { locale } = this.props;
        const {
            nodeContainerLabel,
            pubNoData,
            containerNameLabel,
            containerImageLabel,
            containerIdLabel,
            imageVersionLabel,
            containerPortsLabel,
            containerMountLabel,
            containerStatusLabel,
            containerCommandLabel,
            operation,
            containerStopCmd,
            containerRemoveCmd,
            containerStartCmd,
            containerLogLabel,
            containerInspectLabel,
            containerRestartCmd,
            containerNamePlaceholder,
            containerTerm,
            query,
            create,
            nodeLogLabel,
            nodeNameLabel,
        } = locale;

        const nodeName = this.props.match.params.nodeName;

        return (
            <div className="main-container">
                <Loading shape="flower" style={{ position: 'relative', width: '100%', }} visible={this.state.loading} tip="Loading..." color="#333">
                    <Row className="demo-row" style={{ marginBottom: 10, padding: 0, }}>
                        <Col span="24">
                            <Form inline field={this.field}>
                                <FormItem label={nodeNameLabel}>
                                    <Input disabled style={{ width: 100 }} value={nodeName} />
                                </FormItem>
                                <FormItem label={containerNameLabel}>
                                    <Input
                                      placeholder={containerNamePlaceholder}
                                      style={{ width: 200 }}
                                      value={nameInput}
                                      onChange={nameInput => this.setState({ nameInput })}
                                      onPressEnter={() => this.setState({ currentPage: 1 },
                                          () => this.queryContainers())}
                                    />
                                </FormItem>
                                <FormItem label="">
                                    <Button
                                      type="primary"
                                      onClick={() => this.setState({ currentPage: 1 },
                                          () => this.queryContainers())}
                                      style={{ marginRight: 10 }}
                                    >
                                        {query}
                                    </Button>
                                </FormItem>
                                <FormItem label="" style={{ float: 'right' }}>
                                    <Button type="secondary" onClick={() => this.openDeployDialog()}>
                                        {' '}{create}{' '}
                                    </Button>
                                    {' '}
                                    <Button type="secondary" onClick={() => this.openNodeLogDialog()}>
                                        {' '}{nodeLogLabel}{' '}
                                    </Button>
                                    {' '}
                                </FormItem>
                            </Form>
                        </Col>
                    </Row>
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
                                <Column
                                  title={containerCommandLabel}
                                  cell={(value, index, record) => {
                                      let command = record.command;
                                      let shortCommand = '';
                                      if (command.length <= 12) {
                                          shortCommand = command;
                                      } else {
                                          shortCommand = command.substring(0, 12) + '...';
                                      }
                                      return (
                                          <div title={command}>{shortCommand}</div>
                                      );
                                  }
                                }
                                />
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
                                      let key = record.containerId.substring(0, 12);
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
                                              eles.push(
                                                  <span key={key + '-term'} style={{ marginRight: 5 }}>
                                                      {containerTerm}
                                                  </span>
                                              );
                                              eles.push(
                                                  <span key={key + '-stop'} style={{ marginRight: 5 }}>
                                                      {containerStopCmd}
                                                  </span>
                                              );
                                              eles.push(
                                                  <span key={key + '-restart'} style={{ marginRight: 5 }}>
                                                      {containerRestartCmd}
                                                  </span>
                                              );
                                              eles.push(
                                                  <span key={key + '-remove'} style={{ marginRight: 5 }}>
                                                      {containerRemoveCmd}
                                                  </span>
                                              );
                                          } else {
                                              eles.push(
                                                  <a key={key + '-log'} onClick={() => this.logContainer(record)} style={{ marginRight: 5 }}>
                                                      {containerLogLabel}
                                                  </a>
                                              );
                                              eles.push(
                                                  <a onClick={() => this.openTerm(record)} key={key + '-term'} style={{ marginRight: 5 }}>
                                                      {containerTerm}
                                                  </a>
                                              );
                                              eles.push(
                                                  <a key={key + '-stop'} onClick={() => this.stopContainer(record)} style={{ marginRight: 5 }}>
                                                      {containerStopCmd}
                                                  </a>
                                              );
                                              eles.push(
                                                  <a key={key + '-restart'} onClick={() => this.restartContainer(record)} style={{ marginRight: 5 }}>
                                                      {containerRestartCmd}
                                                  </a>
                                              );
                                              eles.push(
                                                  <span key={key + '-remove'} style={{ marginRight: 5 }}>
                                                      {containerRemoveCmd}
                                                  </span>
                                              );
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
                                          eles.push(
                                              <span key={key + '-term'} style={{ marginRight: 5 }}>
                                                      {containerTerm}
                                              </span>
                                          );
                                          eles.push(
                                              <a key={key + '-start'} onClick={() => this.startContainer(record)} style={{ marginRight: 5 }}>
                                                  {containerStartCmd}
                                              </a>
                                          );

                                          eles.push(
                                              <a key={key + '-restart'} onClick={() => this.restartContainer(record)} style={{ marginRight: 5 }}>
                                                  {containerRestartCmd}
                                              </a>
                                          );
                                          eles.push(
                                              <a key={key + '-remove'} onClick={() => this.removeContainer(record)} style={{ marginRight: 5 }}>
                                                  {containerRemoveCmd}
                                              </a>
                                          );
                                      } else if (status == 7) {
                                          eles.push(
                                              <a key={key + '-log'} onClick={() => this.logContainer(record)} style={{ marginRight: 5 }}>
                                                  {containerLogLabel}
                                              </a>
                                          );
                                          eles.push(
                                              <a key={key + '-remove'} onClick={() => this.removeContainer(record)} style={{ marginRight: 5 }}>
                                                  {containerRemoveCmd}
                                              </a>
                                          );
                                      } else {
                                          eles.push(
                                              <span key={key + '-log'} style={{ marginRight: 5 }}>
                                                  {containerLogLabel}
                                              </span>
                                          );
                                          eles.push(
                                              <span key={key + '-remove'} style={{ marginRight: 5 }}>
                                                  {containerRemoveCmd}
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
                <NodeDeployDialog
                  ref={this.deployDialog}
                  openLoading={() => this.openLoading()}
                  closeLoading={() => this.closeLoading()}
                />
                <CodeMirrorDialog ref={this.codeDialog} />
            </div>
        );
    }
}

export default NodeContainers;