import {
    Button,
    ConfigProvider, Dialog,
    Field,
    Form,
    Grid,
    Input,
    Loading,
    Pagination,
    Table,
    Tab
} from '@alifd/next';
import React from 'react';
import PropTypes from 'prop-types';
import { request } from '../../globalLib';
import './Deployments.scss';
import { isJsonString } from '../../utils/nacosutil';
import ScaleAppDialog from '../Scaling';
const FormItem = Form.Item;
const { Row, Col } = Grid;
const { Column } = Table;

const { token = '{}' } = localStorage;
const { roleName } = isJsonString(token) ? JSON.parse(token).data || {} : {};

const defaultDeployments = 'deployments';
const defaultStatefulSets = 'statefulsets';

@ConfigProvider.config
class Deployments extends React.Component {

    static displayName = 'Deployments';

    static propTypes = {
        locale: PropTypes.object,
    };

    constructor(props) {
        super(props);
        this.state = {
            loading: true,
            total: 0,
            pageSize: 10,
            currentPage: 1,
            appInput: '',
            dataSource: [],
            resources: defaultDeployments,
        };
        this.field = new Field(this);
        this.scaleAppDialog = React.createRef();
    }

    queryAppList = (resources) => {
        const { currentPage, pageSize, appInput } = this.state;
        let data = {};
        data.pageNo = currentPage;
        data.pageSize = pageSize;
        data.appName = appInput;
        data.resource = resources;

        let sortBy = 'updateTime';
        if (resources == defaultStatefulSets) {
            sortBy = 'createTime';
        }
        data.sortBy = sortBy;
        request({
            url: 'ops/kubephere/resources',
            method: 'GET',
            data,
            success: (res) => {
                if (!res.success) {
                    this.setState({ loading: false, resources });
                    return;
                }

                let pageData = res.data;
                this.setState({
                    loading: false,
                    dataSource: pageData.items,
                    resources,
                    total: pageData.totalItems,
                });
            },
            error: () =>
                this.setState({
                    loading: false,
                    dataSource: [],
                    total: 0,
                    resources,
                    currentPage: 1,
                }),
        });
    }

    componentDidMount() {
        this.queryAppList(defaultDeployments);
    }

    componentWillUnmount() {
        this.setState({ loading: false });
    }

    viewApp = (record) => {
        const { resources } = this.state;
        location.href = '#/deployDetail/' + resources + '/' + record.metadata.name;
    }

    applyDeployApp = (record) => {
        let deployInfo = {};
        deployInfo.appName = record.metadata.name;
        deployInfo.imageVersion = record.spec.template.spec.containers[0].image;
        deployInfo.replicas = '-1';
    }

    scaleApp = (record) => {
        let app = {};
        app.appName = record.metadata.name;
        app.replicas = record.spec.replicas + '';
        this.scaleAppDialog.current.getInstance().show(app);
    }

    restartApp = (record) => {
        const { restartPrompt, restartContent, errorPrompt } = this.props.locale;
        const { resources } = this.state;

        const parameter = [
            `appName=${record.metadata.name}`,
            `resources=${resources}`,
        ];

        let content = restartContent + record.metadata.name;
        Dialog.confirm({
            title: restartPrompt,
            content,
            onOk: () => {
                request({
                    url: `/ops/kubephere/restart?${parameter.join('&')}`,
                    method: 'PATCH',
                    success: (res) => {
                        if (!res.success) {
                            Dialog.error({
                                title: errorPrompt,
                                content: res.msg,
                            });
                        }
                    },
                });
            }
        });
    }

    onTabChange = (key) => {
        this.setState({
            total: 0,
            pageSize: 10,
            currentPage: 1,
            appInput: '',
            dataSource: [],
        });
        let resources = key;
        setTimeout(() => {
            this.queryAppList(resources);
        }, 50);
    }

    render() {
        const { locale } = this.props;
        const { appInput, resources } = this.state;
        const {
            payload,
            appLabel,
            appPlaceholder,
            query,
            columnAppName,
            columnStatus,
            columnUpdate,
            pubNoData,
            operation,
            viewApp,
            restartApp,
            scaleApp,
            deploymentLabel,
            statesetLabel
        } = locale;
        const { init, getValue } = this.field;
        this.init = init;
        this.getValue = getValue;

        const tabs = [
            { tab: deploymentLabel, key: defaultDeployments, content: deploymentLabel },
            { tab: statesetLabel, key: defaultStatefulSets, content: statesetLabel },
        ];

        return (
            <div className="main-container deployments">
                <Loading shape="flower" style={{ position: 'relative', width: '100%', }} visible={this.state.loading} tip="Loading..." color="#333">
                    <Tab shape={'pure'} onChange={this.onTabChange} lazyLoad={false}>
                        {tabs.map(item => <Tab.Item key={item.key} title={item.tab}>{item.content}</Tab.Item>)}
                    </Tab>
                    <Row className="demo-row" style={{ marginBottom: 10, padding: 0, }}>
                        <Col span="24">
                            <Form inline field={this.field}>
                                <FormItem label={appLabel}>
                                  <Input
                                    placeholder={appPlaceholder}
                                    style={{ width: 200 }}
                                    value={appInput}
                                    onChange={appInput => this.setState({ appInput })}
                                    onPressEnter={() => this.setState({ currentPage: 1, resources },
                                        () => this.queryAppList(resources))}
                                  />
                                </FormItem>
                                <FormItem label="">
                                  <Button
                                    type="primary"
                                    onClick={() => this.setState({ currentPage: 1, resources },
                                        () => this.queryAppList(resources))}
                                    style={{ marginRight: 10 }}
                                  >
                                        {query}
                                  </Button>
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
                                <Column title={columnAppName} dataIndex="metadata.name" />
                                <Column
                                  title={columnStatus}
                                  cell={(value, index, record) => {
                                      let status = '停止(0/0)';
                                      let all = record.spec.replicas;
                                      let style = 'bi-circle-fill-gray';
                                      if (all > 0) {
                                          let readyNum = record.status.readyReplicas === undefined ? 0 : record.status.readyReplicas;
                                          status = '运行(' + readyNum + '/' + all + ')';
                                          style = 'bi-circle-fill';
                                      }
                                      return (
                                          <div className="deploy-status">
                                              <svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" fill="currentColor" className={`${style}`} viewBox="0 0 8 8" >
                                                  <circle cx="4" cy="4" r="4" />
                                              </svg>
                                              {status}
                                          </div>
                                      );
                                  }
                                  }
                                />
                                <Column
                                  title={columnUpdate}
                                  cell={(value, index, record) => {
                                      let time = '';
                                      if (resources == defaultDeployments) {
                                          let conditions = record.status.conditions;
                                          let len = conditions.length;
                                          let lastTime = conditions[len - 1].lastUpdateTime;
                                          time = new Date(lastTime).toLocaleString();
                                      } else if (resources == defaultStatefulSets) {
                                          let metaInfo = record.metadata;
                                          let createTime = metaInfo.creationTimestamp;
                                          time = new Date(createTime).toLocaleString();
                                      }
                                      return (<div>{time}</div>);
                                  }}
                                />
                                <Column
                                  title={operation}
                                  align={'center'}
                                  cell={(value, index, record) => {
                                      let ops = [];
                                      let permission = record.permission;
                                      ops.push(
                                          <a onClick={() => this.viewApp(record)} style={{ marginRight: 5 }} key={index + '-v'} title={viewApp}>
                                              <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" fill="currentColor" className="bi bi-file-earmark-text" viewBox="0 0 16 16">
                                                  <path d="M5.5 7a.5.5 0 0 0 0 1h5a.5.5 0 0 0 0-1h-5zM5 9.5a.5.5 0 0 1 .5-.5h5a.5.5 0 0 1 0 1h-5a.5.5 0 0 1-.5-.5zm0 2a.5.5 0 0 1 .5-.5h2a.5.5 0 0 1 0 1h-2a.5.5 0 0 1-.5-.5z" />
                                                  <path d="M9.5 0H4a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h8a2 2 0 0 0 2-2V4.5L9.5 0zm0 1v2A1.5 1.5 0 0 0 11 4.5h2V14a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1V2a1 1 0 0 1 1-1h5.5z" />
                                              </svg>
                                          </a>
                                      );
                                      if (roleName === 'ADMIN') {
                                          ops.push(
                                              <a onClick={() => this.restartApp(record)} style={{ marginRight: 5 }} key={index + '-r'} title={restartApp}>
                                                  <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" fill="currentColor" className="bi bi-arrow-counterclockwise" viewBox="0 0 16 16">
                                                      <path fillRule="evenodd" d="M8 3a5 5 0 1 1-4.546 2.914.5.5 0 0 0-.908-.417A6 6 0 1 0 8 2v1z" />
                                                      <path d="M8 4.466V.534a.25.25 0 0 0-.41-.192L5.23 2.308a.25.25 0 0 0 0 .384l2.36 1.966A.25.25 0 0 0 8 4.466z" />
                                                  </svg>
                                              </a>
                                          );

                                          ops.push(
                                              <a onClick={() => this.scaleApp(record)} style={{ marginRight: 5 }} key={index + '-s'} title={scaleApp}>
                                                  <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" fill="currentColor" className="bi bi-zoom-in" viewBox="0 0 16 16">
                                                      <path fillRule="evenodd" d="M6.5 12a5.5 5.5 0 1 0 0-11 5.5 5.5 0 0 0 0 11zM13 6.5a6.5 6.5 0 1 1-13 0 6.5 6.5 0 0 1 13 0z" />
                                                      <path d="M10.344 11.742c.03.04.062.078.098.115l3.85 3.85a1 1 0 0 0 1.415-1.414l-3.85-3.85a1.007 1.007 0 0 0-.115-.1 6.538 6.538 0 0 1-1.398 1.4z" />
                                                      <path fillRule="evenodd" d="M6.5 3a.5.5 0 0 1 .5.5V6h2.5a.5.5 0 0 1 0 1H7v2.5a.5.5 0 0 1-1 0V7H3.5a.5.5 0 0 1 0-1H6V3.5a.5.5 0 0 1 .5-.5z" />
                                                  </svg>
                                              </a>
                                          );
                                      } else if (roleName === 'RPM') {
                                          if (permission) {
                                              ops.push(
                                                  <a onClick={() => this.restartApp(record)} style={{ marginRight: 5 }} key={index + '-r'} title={restartApp}>
                                                      <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" fill="currentColor" className="bi bi-arrow-counterclockwise" viewBox="0 0 16 16">
                                                          <path fillRule="evenodd" d="M8 3a5 5 0 1 1-4.546 2.914.5.5 0 0 0-.908-.417A6 6 0 1 0 8 2v1z" />
                                                          <path d="M8 4.466V.534a.25.25 0 0 0-.41-.192L5.23 2.308a.25.25 0 0 0 0 .384l2.36 1.966A.25.25 0 0 0 8 4.466z" />
                                                      </svg>
                                                  </a>
                                              );

                                              ops.push(
                                                  <a onClick={() => this.scaleApp(record)} style={{ marginRight: 5 }} key={index + '-s'} title={scaleApp}>
                                                      <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" fill="currentColor" className="bi bi-zoom-in" viewBox="0 0 16 16">
                                                          <path fillRule="evenodd" d="M6.5 12a5.5 5.5 0 1 0 0-11 5.5 5.5 0 0 0 0 11zM13 6.5a6.5 6.5 0 1 1-13 0 6.5 6.5 0 0 1 13 0z" />
                                                          <path d="M10.344 11.742c.03.04.062.078.098.115l3.85 3.85a1 1 0 0 0 1.415-1.414l-3.85-3.85a1.007 1.007 0 0 0-.115-.1 6.538 6.538 0 0 1-1.398 1.4z" />
                                                          <path fillRule="evenodd" d="M6.5 3a.5.5 0 0 1 .5.5V6h2.5a.5.5 0 0 1 0 1H7v2.5a.5.5 0 0 1-1 0V7H3.5a.5.5 0 0 1 0-1H6V3.5a.5.5 0 0 1 .5-.5z" />
                                                      </svg>
                                                  </a>
                                              );
                                          } else {
                                              ops.push(
                                                  <span style={{ marginRight: 37 }} key={index + '-r'} title={restartApp}>
                                                      &nbsp;
                                                  </span>
                                              );
                                          }
                                      }
                                      return (
                                          <div>
                                              {ops}
                                          </div>
                                      );
                                  }
                                  }
                                />
                            </Table>
                        </Col>
                    </Row>
                    {this.state.total > this.state.pageSize && (
                        <div
                          style={{
                              marginTop: 10,
                              textAlign: 'right',
                          }}
                        >
                            <Pagination
                              current={this.state.currentPage}
                              total={this.state.total}
                              pageSize={this.state.pageSize}
                              onChange={currentPage =>
                                  this.setState({ currentPage, resources }, () => this.queryAppList(resources))
                              }
                            />
                        </div>
                    )}
                </Loading>
                <ScaleAppDialog
                  ref={this.scaleAppDialog}
                  openLoading={() => this.openLoading()}
                  closeLoading={() => this.closeLoading()}
                />
            </div>
        );
    }
}

export default Deployments;