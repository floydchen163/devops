import React from 'react';

import { request } from '../../globalLib';
import './DeployDetail.scss';
import DeployLogDialog from '../DeployLogDialog';

import {
    Form,
    Grid,
    Loading,
    Table,
    ConfigProvider,
} from '@alifd/next';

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
        const appName = this.props.match.params.appName;
        let data = {};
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
        let podName = record.metadata.name;
        let containerName = '';
        if (record.status.containerStatuses !== undefined) {
            containerName = record.status.containerStatuses[0].name;
        }
        window.open('#/termDialog/' + podName + '/' + containerName, '_blank', 'toolbar=no,location=no,directories=no,menubar=no,scrollbars=no,resizable=no,status=no,width=800,height=600');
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
                                      return (
                                          <div>
                                              <a onClick={() => this.viewLogs(record)} style={{ marginRight: 5 }} >
                                                  {viewLogLabel}
                                              </a>
                                              <a onClick={() => this.openTerm(record)} style={{ marginRight: 5 }} >
                                                  {openTermLabel}
                                              </a>
                                          </div>
                                      );
                                  }
                                  }
                                />
                            </Table>
                        </Col>
                    </Row>
                </Loading>
                <DeployLogDialog ref={this.deployLogDialog} />
            </div>
        );
    }
}

export default DeployDetail;