import {
    Button,
    ConfigProvider,
    Field,
    Form,
    Input,
    Loading,
    Pagination,
    Grid,
    Table, Dialog,
} from '@alifd/next';
import React from 'react';
import PropTypes from 'prop-types';
import { request } from '../../globalLib';
import './UserAppList.scss';
import { isJsonString } from '../../utils/nacosutil';
import RollbackDialog from '../RollbackDialog';

const FormItem = Form.Item;
const { Row, Col } = Grid;
const { Column } = Table;

const { token = '{}' } = localStorage;
const { roleName } = isJsonString(token) ? JSON.parse(token).data || {} : {};

@ConfigProvider.config
class UserAppList extends React.Component {

    static displayName = 'UserAppList';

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
        this.rollbackDialog = React.createRef();
    }

    componentDidMount() {
        this.queryAppList();
    }

    queryAppList() {
        const { currentPage, pageSize, appInput } = this.state;
        let data = {};
        data.pageNum = currentPage;
        data.pageSize = pageSize;
        data.name = appInput;
        request({
            url: 'ops/app/userSearch',
            method: 'POST',
            dataType: 'json',
            data,
            success: res => {
                if (!res.success) {
                    return;
                }

                let pageData = res.data;
                let list = pageData.list;
                let data;
                if (list === undefined || list == null || list.length <= 0) {
                    data = [];
                } else {
                    data = list;
                }

                this.setState({
                    dataSource: data,
                    total: pageData.total,
                });
            },
            error: () =>
                this.setState({
                    dataSource: [],
                    total: 0,
                    currentPage: 0,
                }),
        });
    }

    restartApp = (record) => {
        let appName = record.appName;
        const { restartContainerPrompt, restartContentPrompt } = this.props.locale;
        const params = [
            `appName=${appName}`,
        ];

        Dialog.confirm({
                title: restartContainerPrompt,
                content: restartContentPrompt + appName,
                onOk: () => {
                    request({
                        method: 'GET',
                        url: `ops/app/restart?${params.join('&')}`,
                        success: (res) => {
                            this.setState({
                                loading: false,
                            });
                            if (!res.success) {
                                Dialog.error({
                                    title: '错误提示',
                                    content: res.msg,
                                });
                                return;
                            }

                            location.href = '#/appContainer/' + appName;
                        },
                        error: res => {
                            this.setState({
                                loading: false,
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

    viewApp = (record) => {
        const { resources } = this.state;
        location.href = '#/appContainer/' + record.appName;
    }

    rollback = (record) => {
        let app = {};
        app.appName = record.appName;
        this.rollbackDialog.current.getInstance().show(app);
    }

    redirectCallback = () => {
        location.href = '#/applyDeployList';
    }

    render() {
        const { locale = {} } = this.props;
        const {
            appManager,
            appNameLabel,
            appNamePlaceholder,
            query,
            pubNoData,
            columnAppName,
            columnServiceLineName,
            statusLabel,
            columnModifiedTime,
            machineLabel,
            operation,
            viewApp,
            restartApp,
            rollback,
        } = locale;

        const { appInput, currentPage } = this.state;
        const { init, getValue } = this.field;
        this.init = init;
        this.getValue = getValue;
        return (
            <div className="main-container app-management">
                <Loading shape="flower" style={{ position: 'relative', width: '100%', }} visible={this.state.loading} tip="Loading..." color="#333">
                    <Row className="demo-row" style={{ marginBottom: 10, padding: 0, }}>
                        <Col span="24">
                            <Form inline field={this.field}>
                                <FormItem label={appNameLabel}>
                                    <Input
                                      placeholder={appNamePlaceholder}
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
                            >
                                <Column title={columnAppName} dataIndex="appName" />
                                <Column title={columnServiceLineName} dataIndex="serviceLineName" />
                                <Column
                                  title={statusLabel}
                                  cell={(value, index, record) => {
                                      let status = '停止(0)';
                                      let style = 'bi-circle-fill-gray';
                                      let hosts = (record.hosts === undefined) ? [] : record.hosts;
                                      if (hosts.length > 0) {
                                          let runNum = 0;
                                          hosts.forEach(e => {
                                              if (e.status == 3 && e.healthy !== false) {
                                                  runNum = runNum + 1;
                                              }
                                          });
                                          status = '运行(' + runNum + '/' + hosts.length + ')';
                                          if (runNum > 0) {
                                              style = 'bi-circle-fill';
                                          }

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
                                  title={machineLabel}
                                  cell={(value, index, record) => {
                                      let hosts = (record.hosts === undefined) ? [] : record.hosts;
                                      let ipEles = [];
                                      hosts.forEach(e => {
                                          let label = e.ip;
                                          if (e.healthy === false) {
                                              label = e.ip + ' ✗';
                                          }
                                          ipEles.push(<div key={e.ip} style={e.healthy === false ? { color: 'red' } : {}}>{label}</div>);
                                      });

                                      return (
                                          <div>{ipEles}</div>
                                      );
                                  }
                                }
                                />
                                <Column title={columnModifiedTime} dataIndex="gmtModified" />
                                <Column
                                  title={operation}
                                  align="center"
                                  cell={(value, index, record) => {
                                      let ops = [];
                                      ops.push(
                                          <a onClick={() => this.viewApp(record)} style={{ marginRight: 6 }} key={index + '-v'} title={viewApp}>
                                              <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" fill="currentColor" className="bi bi-file-earmark-text" viewBox="0 0 16 16">
                                                  <path d="M5.5 7a.5.5 0 0 0 0 1h5a.5.5 0 0 0 0-1h-5zM5 9.5a.5.5 0 0 1 .5-.5h5a.5.5 0 0 1 0 1h-5a.5.5 0 0 1-.5-.5zm0 2a.5.5 0 0 1 .5-.5h2a.5.5 0 0 1 0 1h-2a.5.5 0 0 1-.5-.5z" />
                                                  <path d="M9.5 0H4a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h8a2 2 0 0 0 2-2V4.5L9.5 0zm0 1v2A1.5 1.5 0 0 0 11 4.5h2V14a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1V2a1 1 0 0 1 1-1h5.5z" />
                                              </svg>
                                          </a>
                                      );

                                      if (roleName === 'ADMIN' || roleName === 'RPM') {
                                          ops.push(
                                              <a onClick={() => this.restartApp(record)} style={{ marginRight: 6 }} key={index + '-r'} title={restartApp}>
                                                  <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" fill="currentColor" className="bi bi-arrow-counterclockwise" viewBox="0 0 16 16">
                                                      <path fillRule="evenodd" d="M8 3a5 5 0 1 1-4.546 2.914.5.5 0 0 0-.908-.417A6 6 0 1 0 8 2v1z" />
                                                      <path d="M8 4.466V.534a.25.25 0 0 0-.41-.192L5.23 2.308a.25.25 0 0 0 0 .384l2.36 1.966A.25.25 0 0 0 8 4.466z" />
                                                  </svg>
                                              </a>
                                          );

                                          ops.push(
                                              <a onClick={() => this.rollback(record)} style={{ marginRight: 6 }} key={index + '-rollback'} title={rollback}>
                                                  <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" fill="currentColor" className="bi bi-repeat" viewBox="0 0 16 16">
                                                      <path d="M11 5.466V4H5a4 4 0 0 0-3.584 5.777.5.5 0 1 1-.896.446A5 5 0 0 1 5 3h6V1.534a.25.25 0 0 1 .41-.192l2.36 1.966c.12.1.12.284 0 .384l-2.36 1.966a.25.25 0 0 1-.41-.192Zm3.81.086a.5.5 0 0 1 .67.225A5 5 0 0 1 11 13H5v1.466a.25.25 0 0 1-.41.192l-2.36-1.966a.25.25 0 0 1 0-.384l2.36-1.966a.25.25 0 0 1 .41.192V12h6a4 4 0 0 0 3.585-5.777.5.5 0 0 1 .225-.67Z" />
                                                  </svg>
                                              </a>
                                          );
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
                                  this.setState({ currentPage }, () => this.queryAppList())
                            }
                            />
                        </div>
                    )}
                </Loading>
                <RollbackDialog
                  ref={this.rollbackDialog}
                  callback={() => this.redirectCallback()}
                  openLoading={() => this.openLoading()}
                  closeLoading={() => this.closeLoading()}
                />
            </div>
        );
    }
}

export default UserAppList;