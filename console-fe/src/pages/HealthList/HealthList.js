import React from 'react';
import PropTypes from 'prop-types';
import { request } from '../../globalLib';
import './HealthList.scss';
import EditAlarmDialog from '../AlarmConfig';

import {
    Button,
    Field,
    Form,
    Grid,
    Input,
    Loading,
    Pagination,
    Table,
    Dialog,
    Message,
    ConfigProvider,
    Select,
} from '@alifd/next';

const FormItem = Form.Item;
const { Row, Col } = Grid;
const { Column } = Table;

@ConfigProvider.config
class HealthList extends React.Component {

    static displayName = 'HealthList';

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
        this.editAlarmDialog = React.createRef();
    }

    componentDidMount() {
        this.queryHealthList();
    }

    queryHealthList() {
        const { currentPage, pageSize, appInput } = this.state;
        let data = {};
        data.pageNum = currentPage;
        data.pageSize = pageSize;
        data.name = appInput;
        request({
            url: 'ops/health/list',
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

    enableHealth = (record) => {
        const { openLabel, closeLabel, alarmTitle, alarmPrompt } = this.props.locale;
        let content = '';
        if (record.enable) {
            content = record.appName + alarmPrompt + openLabel;
        } else {
            content = record.appName + alarmPrompt + closeLabel;
        }
        Dialog.confirm({
            title: alarmTitle,
            content,
            onOk: () => {
                request({
                    method: 'POST',
                    url: 'ops/health/enableAlarm',
                    data: record,
                    dataType: 'json',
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
                        this.queryHealthList();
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
    };

    configAlarm(record) {
        try {
            let sn = record.appName;
            let alarmConfig = record.alarmConfig ? record.alarmConfig : { appName: sn };
            this.editAlarmDialog.current.getInstance().show(alarmConfig);
        } catch (error) {}
    }


    render() {
        const { locale = {} } = this.props;
        const {
            healthManager,
            appNameLabel,
            appNamePlaceholder,
            query,
            pubNoData,
            columnAppName,
            columnServiceName,
            columnHealthPath,
            columnModifiedTime,
            columnInstanceLabel,
            operation,
            columnHealthType,
            closeLabel,
            openLabel,
            configLabel,
        } = locale;

        const { appInput, currentPage } = this.state;
        const { init, getValue } = this.field;
        this.init = init;
        this.getValue = getValue;

        return (
            <div className="main-container health-management">
                <Loading shape="flower" style={{ position: 'relative', width: '100%', }} visible={this.state.loading} tip="Loading..." color="#333">
                    <h3 className="page-title">
                        <span className="title-item">{healthManager}</span>
                    </h3>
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
                                          () => this.queryHealthList())}
                                    />
                                </FormItem>
                                <FormItem label="">
                                    <Button
                                      type="primary"
                                      onClick={() => this.setState({ currentPage: 1 },
                                          () => this.queryHealthList())}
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
                              <Column title={columnServiceName} dataIndex="serviceName" />
                              <Column title={columnHealthPath} dataIndex="healthPath" />
                              <Column
                                title={columnHealthType}
                                cell={(value, index, record) => {
                                    let healthType = record.healthType;
                                    let type = 'UP';
                                    if (healthType == 1) {
                                        type = 'Up';
                                    } else if (healthType == 2) {
                                        type = 'httpCode';
                                    } else if (healthType == 3) {
                                        type = 'TCP';
                                    }

                                    return (
                                        <div>{type}</div>
                                    );
                                }
                                }
                              />
                              <Column
                                title={columnInstanceLabel}
                                cell={(value, index, record) => {
                                    let instances = record.instances ? record.instances : [];
                                    let instanceEles = [];
                                    instances.forEach(e => {
                                        let show = e.ip + ':' + e.port;
                                        let status = 'red';
                                        if (!record.enable) {
                                            status = 'gray';
                                        } else if (e.status) {
                                            status = 'green';
                                        } else {
                                            status = 'red';
                                        }
                                        instanceEles.push(<div key={e.ip}><span className={status}>{show}</span></div>);
                                    });
                                    return (
                                       <div>{instanceEles}</div>
                                    );
                                  }
                                  }
                              />
                              <Column title={columnModifiedTime} dataIndex="gmtModified" />
                              <Column
                                title={operation}
                                align="center"
                                cell={(value, index, record) => {
                                    let enable = record.enable;
                                    let app = {};
                                    app.appName = record.appName;
                                    app.enable = !record.enable;
                                    let showLabel = '';
                                    if (enable) {
                                        showLabel = closeLabel;
                                    } else {
                                        showLabel = openLabel;
                                    }
                                    return (
                                        <div>
                                            <a onClick={() => this.configAlarm(record)} style={{ marginRight: 5 }}>
                                                {configLabel}
                                            </a>
                                            <a onClick={() => this.enableHealth(app)} style={{ marginRight: 5 }}>
                                                {showLabel}
                                            </a>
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
                                  this.setState({ currentPage }, () => this.queryHealthList())
                              }
                            />
                        </div>
                    )}
                </Loading>
                <EditAlarmDialog
                  ref={this.editAlarmDialog}
                  openLoading={() => this.openLoading()}
                  closeLoading={() => this.closeLoading()}
                  queryServiceList={() => this.setState({ currentPage }, () => this.queryHealthList())}
                />
            </div>
        );
    }
}

export default HealthList;