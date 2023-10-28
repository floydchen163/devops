import React from 'react';

import { request } from '../../globalLib';

import {
    Grid,
    Loading,
    Table,
    ConfigProvider,
    Dialog,
    Message,
} from '@alifd/next';
import PropTypes from 'prop-types';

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
            name: '',
            loading: false,
            total: 0,
            pageSize: 100,
            currentPage: 1,
            dataSource: [],
        };
    }

    componentDidMount() {
        this.queryContainers();
        this.timer = setInterval(() => {
            this.queryContainers();
        }, 5000);
    }

    componentWillUnmount() {
        if (this.timer != null) {
            clearInterval(this.timer);
        }
    }

    queryContainers = () => {
        const nodeId = this.props.match.params.id;
        const { name } = this.state;
        let data = {};
        data.id = nodeId;
        data.name = name;

        request({
            url: 'ops/container/list',
            method: 'GET',
            data,
            success: (res) => {
                if (!res.success) {
                    return;
                }

                let pageData = res.data;
                this.setState({
                    dataSource: pageData,
                    total: pageData.length,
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
                request({
                    method: 'GET',
                    url: `ops/container/start?${params.join('&')}`,
                    success: res => {
                        if (!res.success) {
                            Dialog.error({
                                title: '错误提示',
                                content: res.msg,
                                overflowScroll: true,
                            });
                            return;
                        }
                        this.queryContainers();
                    },

                    error: res => {
                        Dialog.error({
                            title: '错误提示',
                            content: res.msg,
                            overflowScroll: true,
                        });
                    }
                });
            }
        });
    }

    // 删除容器
    removeContainer = (record) => {

    }

    render() {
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
        } = locale;

        const nodeName = this.props.match.params.nodeName;

        return (
            <div className="main-container">
                <Loading shape="flower" style={{ position: 'relative', width: '100%', }} visible={this.state.loading} tip="Loading..." color="#333">
                    <h3 className="page-title">
                        <span className="title-item">{nodeContainerLabel}-{nodeName}</span>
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
                                      image = image.replaceAll('192.168.10.31/', '');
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
                                        return (
                                            <div style={{ whiteSpace: 'pre' }}>{mount}</div>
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
                                      console.log('status---' + status);
                                      let eles = [];
                                      // 运行
                                      let key = record.containerId.substring(0, 12);
                                      if (status == 3) {
                                          eles.push(
                                              <a key={key + '-stop'} onClick={() => this.stopContainer(record)} style={{ marginRight: 5 }}>
                                                  {containerStopCmd}
                                              </a>
                                          );
                                      } else if (status == 1 || status == 5 || status == 6) {
                                          eles.push(
                                              <a key={key + '-start'} onClick={() => this.startContainer(record)} style={{ marginRight: 5 }}>
                                                  {containerStartCmd}
                                              </a>
                                          );
                                      }

                                      eles.push(
                                          <a key={key + '-remove'} onClick={() => this.removeContainer(record)} style={{ marginRight: 5 }}>
                                              {containerRemoveCmd}
                                          </a>
                                      );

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
            </div>
        );
    }
}

export default NodeContainers;