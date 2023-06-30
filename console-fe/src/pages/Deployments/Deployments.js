import {
    Button,
    ConfigProvider, Dialog,
    Field,
    Form,
    Grid,
    Input,
    Loading,
    Pagination,
    Table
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

@ConfigProvider.config
class Deployments extends React.Component {

    static displayName = 'Deployments';

    static propTypes = {
        locale: PropTypes.object,
    };

    constructor(props) {
        super(props);
        this.state = {
            loading: false,
            total: 0,
            pageSize: 10,
            currentPage: 1,
            appInput: '',
            dataSource: [],
        };
        this.field = new Field(this);
        this.scaleAppDialog = React.createRef();
    }

    queryAppList = () => {
        const { currentPage, pageSize, appInput } = this.state;
        let data = {};
        data.pageNo = currentPage;
        data.pageSize = pageSize;
        data.appName = appInput;
        data.resource = 'deployments';
        data.sortBy = 'updateTime';
        request({
            url: 'ops/kubephere/resources',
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
            error: () =>
                this.setState({
                    dataSource: [],
                    total: 0,
                    currentPage: 1,
                }),
        });
    }

    componentDidMount() {
        this.queryAppList();
    }

    viewApp = (record) => {
        location.href = '#/deployDetail/' + record.metadata.name;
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

        const parameter = [
            `appName=${record.metadata.name}`,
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

    render() {
        const { locale } = this.props;
        const { appInput } = this.state;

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
        } = locale;
        const { init, getValue } = this.field;
        this.init = init;
        this.getValue = getValue;

        return (
            <div className="main-container deployments">
                <Loading shape="flower" style={{ position: 'relative', width: '100%', }} visible={this.state.loading} tip="Loading..." color="#333">
                    <h3 className="page-title">
                        <span className="title-item">{payload}</span>
                    </h3>
                    <Row className="demo-row" style={{ marginBottom: 10, padding: 0, }}>
                        <Col span="24">
                            <Form inline field={this.field}>
                                <FormItem label={appLabel}>
                                  <Input
                                    placeholder={appPlaceholder}
                                    style={{ width: 200 }}
                                    value={appInput}
                                    onChange={appInput => this.setState({ appInput })}
                                    onPressEnter={() => this.setState({ currentPage: 1 },
                                        () => this.queryAppList())}
                                  />
                                </FormItem>
                                <FormItem label="">
                                  <Button
                                    type="primary"
                                    onClick={() => this.setState({ currentPage: 1 },
                                        () => this.queryAppList())}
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
                                // rowProps={row => this.rowColor(row)}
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
                                      let conditions = record.status.conditions;
                                      let len = conditions.length;
                                      let lastTime = conditions[len - 1].lastUpdateTime;
                                      let time = new Date(lastTime).toLocaleString();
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
                                          <a onClick={() => this.viewApp(record)} style={{ marginRight: 5 }} key={index + '-v'}>
                                              {viewApp}
                                          </a>
                                      );
                                      if (roleName === 'ADMIN') {
                                          ops.push(
                                              <a onClick={() => this.restartApp(record)} style={{ marginRight: 5 }} key={index + '-r'}>
                                                  {restartApp}
                                              </a>
                                          );
                                          ops.push(
                                              <a onClick={() => this.scaleApp(record)} style={{ marginRight: 5 }} key={index + '-s'}>
                                                  {scaleApp}
                                              </a>
                                          );
                                      } else if (roleName === 'RPM') {
                                          if (permission) {
                                              ops.push(
                                                  <a onClick={() => this.restartApp(record)} style={{ marginRight: 5 }} key={index + '-r'}>
                                                      {restartApp}
                                                  </a>
                                              );
                                              ops.push(
                                                  <a onClick={() => this.scaleApp(record)} style={{ marginRight: 5 }} key={index + '-s'}>
                                                      {scaleApp}
                                                  </a>
                                              );
                                          } else {
                                              ops.push(
                                                  <span style={{ marginRight: 5 }} key={index + '-r'}>
                                                      {restartApp}
                                                  </span>
                                              );
                                              ops.push(
                                                  <span style={{ marginRight: 5 }} key={index + '-s'}>
                                                      {scaleApp}
                                                  </span>
                                              );
                                          }
                                      }
                                      return (
                                          <div>
                                              {ops}
                                          </div>
                                      );
                                  }}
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
                                  this.setState({ currentPage }, () => this.queryAppList())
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