import React from 'react';

import { request } from '../../globalLib';
import './DeployDetail.scss';
import DeployLogDialog from '../DeployLogDialog';

import {
    Grid,
    Loading,
    Table,
    ConfigProvider,
} from '@alifd/next';
import PodDeleteDialog from '../PodDeleteDialog';

const { Row, Col } = Grid;
const { Column } = Table;

@ConfigProvider.config
class DeployDetail extends React.Component {
    static displayName = 'DeployDetail';

    constructor(props) {
        super(props);
        this.state = {
            loading: false,
            total: 0,
            pageSize: 100,
            currentPage: 1,
            dataSource: [],
        };
        this.deployLogDialog = React.createRef();
        this.podDeleteDialog = React.createRef();
    }

    componentDidMount() {
        this.queryDeployDetail();
        this.timer = setInterval(() => {
            this.queryDeployDetail();
        }, 3000);
    }

    componentWillUnmount() {
        if (this.timer != null) {
            clearInterval(this.timer);
        }
    }

    queryDeployDetail = () => {
        const resources = this.props.match.params.resources;
        const appName = this.props.match.params.appName;
        let data = {};
        data.resources = resources;
        data.appName = appName;
        data.sortBy = 'startTime';

        request({
            url: 'ops/kubephere/pods',
            method: 'GET',
            data,
            success: (res) => {
                if (!res.success) {
                    return;
                }

                let pageData = res.data;
                this.setState({
                    dataSource: pageData.items,
                    total: pageData.totalItems,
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

    viewLogs = (record) => {
        let containerInfo = {};
        containerInfo.podName = record.metadata.name;
        let containerName = '';
        if (record.status.containerStatuses !== undefined) {
            containerName = record.status.containerStatuses[0].name;
        }
        containerInfo.containerName = containerName;
        this.deployLogDialog.current.getInstance().show(containerInfo);
    }

    openTerm = (record) => {
        const appName = this.props.match.params.appName;
        let podName = record.metadata.name;
        let containerName = '';
        if (record.status.containerStatuses !== undefined) {
            containerName = record.status.containerStatuses[0].name;
        }
        window.open('#/termDialog/' + appName + '/' + podName + '/' + containerName, '_blank', 'toolbar=no,location=no,directories=no,menubar=no,scrollbars=no,resizable=no,status=no,width=800,height=600');
    }

    deletePod = (record) => {
        const appName = this.props.match.params.appName;
        let podName = record.metadata.name;
        let info = {
            appName,
            podName,
        };

        this.podDeleteDialog.current.getInstance().show(info);
    }

    render() {
        const { locale } = this.props;
        const {
            deployDetailLabel,
            pubNoData,
            columnPodNameLabel,
            columnPodIpLabel,
            columnHostIpLabel,
            columnImageLabel,
            columnStatusLabel,
            columnHostNameLabel,
            operationLabel,
            viewLogLabel,
            columnTimeLabel,
            openTermLabel,
            deletePodLabel,
        } = locale;

        return (
            <div className="main-container deploy-detail-list">
                <Loading shape="flower" style={{ position: 'relative', width: '100%', }} visible={this.state.loading} tip="Loading..." color="#333">
                    <h3 className="page-title">
                        <span className="title-item">{deployDetailLabel}</span>
                    </h3>
                    <Row style={{ padding: 0 }}>
                        <Col span="24" style={{ padding: 0 }}>
                            <Table
                              dataSource={this.state.dataSource}
                              locale={{ empty: pubNoData }}
                            >
                                <Column
                                  title={columnPodNameLabel}
                                  cell={(value, index, record) => {
                                      let podName = record.metadata.name;
                                      let deleteTime = record.metadata.deletionTimestamp;
                                      let style = 'bi-circle-fill-gray';
                                      if (record.status.containerStatuses !== undefined) {
                                          let podReadyStatus = record.status.containerStatuses[0].ready;
                                          if (!podReadyStatus || (deleteTime !== undefined && deleteTime != null)) {
                                              style = 'bi-circle-fill-gray';
                                          } else {
                                              style = 'bi-circle-fill';
                                          }
                                      }

                                      return (
                                          <div>
                                              <svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" fill="currentColor" className={`${style}`} viewBox="0 0 8 8" >
                                                  <circle cx="4" cy="4" r="4" />
                                              </svg>
                                              {podName}
                                          </div>
                                      );
                                  }
                                  }
                                />
                                <Column
                                  title={columnTimeLabel}
                                  cell={(value, index, record) => {
                                      let during = '';
                                      if (record.status.containerStatuses !== undefined) {
                                          let containerStatus = record.status.containerStatuses[0];
                                          if (containerStatus !== undefined) {
                                              let state = containerStatus.state;
                                              if (state !== undefined) {
                                                  let running = state.running;
                                                  if (running !== undefined) {
                                                      let startedAt = running.startedAt;
                                                      let now = new Date();
                                                      let startAtTime = new Date(startedAt);
                                                      let secs = (now.getTime() - startAtTime.getTime()) / 1000;
                                                      during = '运行' + parseInt(secs / 3600) + '小时';
                                                  }
                                              }
                                          }
                                      }

                                      return (
                                          <div>{during}</div>
                                      );
                                  }
                                  }
                                />
                                <Column title={columnHostNameLabel} dataIndex="spec.nodeName" />
                                <Column title={columnHostIpLabel} dataIndex="status.hostIP" />
                                <Column title={columnPodIpLabel} dataIndex="status.podIP" />
                                <Column
                                  title={columnStatusLabel}
                                  cell={(value, index, record) => {
                                      let conditions = record.status.conditions;
                                      let status = '';
                                      if (conditions !== undefined) {
                                          for (let i = 0; i < conditions.length; i++) {
                                              if (conditions[i].status == 'False') {
                                                  status = conditions[i].type;
                                                  break;
                                              }
                                          }
                                      }

                                      if (status == 'Ready') {
                                          status = '就绪中';
                                      }

                                      if (status == 'ContainersReady') {
                                          status = '容器就绪中';
                                      }

                                      if (status == 'PodScheduled') {
                                          status = '调度中';
                                      }

                                      if (status == '') {
                                          status = '运行中';
                                      }

                                      let deleteTime = record.metadata.deletionTimestamp;
                                      if (deleteTime !== undefined && deleteTime != null) {
                                          status = '容器删除中';
                                      }

                                      return (
                                          <div>{status}</div>
                                      );
                                  }
                                  }
                                />

                                <Column
                                  title={columnImageLabel}
                                  cell={(value, index, record) => {
                                      let image = record.spec.containers[0].image;
                                      let idx = image.indexOf('/');
                                      if (idx != -1) {
                                          image = image.substr(idx + 1);
                                      }
                                      return (
                                          <div>{image}</div>
                                      );
                                    }
                                    }
                                />
                                <Column
                                  title={operationLabel}
                                  align="center"
                                  cell={(value, index, record) => {
                                      let ops = [];
                                      let permission = record.permission;
                                      ops.push(
                                          <a onClick={() => this.viewLogs(record)} style={{ marginRight: 5 }} title={viewLogLabel} key={index + '-log'} >
                                              <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" fill="currentColor" className="bi bi-file-earmark-text" viewBox="0 0 16 16">
                                                  <path d="M5.5 7a.5.5 0 0 0 0 1h5a.5.5 0 0 0 0-1h-5zM5 9.5a.5.5 0 0 1 .5-.5h5a.5.5 0 0 1 0 1h-5a.5.5 0 0 1-.5-.5zm0 2a.5.5 0 0 1 .5-.5h2a.5.5 0 0 1 0 1h-2a.5.5 0 0 1-.5-.5z" />
                                                  <path d="M9.5 0H4a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h8a2 2 0 0 0 2-2V4.5L9.5 0zm0 1v2A1.5 1.5 0 0 0 11 4.5h2V14a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1V2a1 1 0 0 1 1-1h5.5z" />
                                              </svg>
                                          </a>
                                      );

                                      if (permission) {
                                          ops.push(
                                              <a onClick={() => this.openTerm(record)} style={{ marginRight: 5 }} title={openTermLabel} key={index + '-console'} >
                                                  <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" fill="currentColor" className="bi bi-terminal" viewBox="0 0 16 16">
                                                      <path d="M6 9a.5.5 0 0 1 .5-.5h3a.5.5 0 0 1 0 1h-3A.5.5 0 0 1 6 9zM3.854 4.146a.5.5 0 1 0-.708.708L4.793 6.5 3.146 8.146a.5.5 0 1 0 .708.708l2-2a.5.5 0 0 0 0-.708l-2-2z" />
                                                      <path d="M2 1a2 2 0 0 0-2 2v10a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V3a2 2 0 0 0-2-2H2zm12 1a1 1 0 0 1 1 1v10a1 1 0 0 1-1 1H2a1 1 0 0 1-1-1V3a1 1 0 0 1 1-1h12z" />
                                                  </svg>
                                              </a>
                                          );

                                          ops.push(
                                              <a onClick={() => this.deletePod(record)} style={{ marginRight: 5 }} title={deletePodLabel} key={index + '-delete'} >
                                                  <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" fill="currentColor" className="bi bi-trash" viewBox="0 0 16 16">
                                                      <path d="M5.5 5.5A.5.5 0 0 1 6 6v6a.5.5 0 0 1-1 0V6a.5.5 0 0 1 .5-.5Zm2.5 0a.5.5 0 0 1 .5.5v6a.5.5 0 0 1-1 0V6a.5.5 0 0 1 .5-.5Zm3 .5a.5.5 0 0 0-1 0v6a.5.5 0 0 0 1 0V6Z" />
                                                      <path d="M14.5 3a1 1 0 0 1-1 1H13v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V4h-.5a1 1 0 0 1-1-1V2a1 1 0 0 1 1-1H6a1 1 0 0 1 1-1h2a1 1 0 0 1 1 1h3.5a1 1 0 0 1 1 1v1ZM4.118 4 4 4.059V13a1 1 0 0 0 1 1h6a1 1 0 0 0 1-1V4.059L11.882 4H4.118ZM2.5 3h11V2h-11v1Z" />
                                                  </svg>
                                              </a>
                                          );
                                      }
                                      return (
                                          <div>{ops}</div>
                                      );
                                  }
                                  }
                                />
                            </Table>
                        </Col>
                    </Row>
                </Loading>
                <DeployLogDialog ref={this.deployLogDialog} />
                <PodDeleteDialog
                  ref={this.podDeleteDialog}
                  queryDeployDetail={() => this.queryDeployDetail()}
                />
            </div>
        );
    }
}

export default DeployDetail;