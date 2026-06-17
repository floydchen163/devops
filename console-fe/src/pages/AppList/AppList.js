import React from 'react';
import PropTypes from 'prop-types';
import { request } from '../../globalLib';
import './AppList.scss';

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
    ConfigProvider, Select,
} from '@alifd/next';
import EditAppDialog from '../AppDialog/EditAppDialog';
import AppTemplateDialog from '../AppTemplateDialog';

const FormItem = Form.Item;
const { Row, Col } = Grid;
const { Column } = Table;

@ConfigProvider.config
class AppList extends React.Component {

    static displayName = 'AppList';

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
            serviceLines: [],
            serviceLineId: 0,
        };
        this.field = new Field(this);
        this.editAppDialog = React.createRef();
        this.appTemplateEditDialog = React.createRef();
    }

    componentDidMount() {
        this.queryAppList();
        this.queryServiceLines();
    }

    openEditAppDialog = (record) => {
        try {
            let app = record;
            this.editAppDialog.current.getInstance().show(app);
        } catch (error) {}
    }

    queryServiceLines = () => {
        let data = {};
        data.pageNum = 1;
        data.pageSize = 500;
        request({
            url: 'ops/line/search',
            method: 'POST',
            data,
            dataType: 'json',
            success: (res) => {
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

                let serviceLines = data;
                this.setState({
                    serviceLines,
                });
            },
            error: () =>
                this.setState({
                    serviceLines: [],
                }),
        });
    }

    queryAppList() {
        const { currentPage, pageSize, appInput, serviceLineId } = this.state;
        let data = {};
        data.pageNum = currentPage;
        data.pageSize = pageSize;
        data.name = appInput;
        data.serviceLineId = serviceLineId;
        request({
            url: 'ops/app/search',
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

    deleteApp = (record) => {
        const { deletePrompt, deleteConfirm } = this.props.locale;
        const parameter = [
            `id=${record.id}`,
        ];
        let deleteContent = deleteConfirm + record.appName;
        Dialog.confirm({
            title: deletePrompt,
            content: deleteContent,
            onOk: () => {
                request({
                    url: `ops/app/delete?${parameter.join('&')}`,
                    method: 'GET',
                    success: (res) => {
                        if (!res.success) {
                            Message.error(res.msg);
                            return;
                        }

                        this.queryAppList();
                    },

                    error: (e) => {
                        Message.error(e);
                    }
                });
            },
        });
    }

    openAppDialog = () => {
        let app = {};
        this.editAppDialog.current.getInstance().show(app);
    };

    editAppTemplate = (record) => {
        let id = record.id;
        this.appTemplateEditDialog.current.getInstance().show(id);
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
            columnServiceName,
            columnCreateTime,
            columnModifiedTime,
            statusLabel,
            machineLabel,
            operation,
            editLabel,
            deleteLabel,
            create,
            editTemplate,
        } = locale;

        const { appInput, currentPage, serviceLines } = this.state;
        const { init, getValue } = this.field;
        this.init = init;
        this.getValue = getValue;

        let selectList = [];
        selectList.push(<Select.Option value={0} key={0}>ALL</Select.Option>);
        serviceLines.forEach(item => {
            selectList.push(<Select.Option value={item.id} key={item.id}>{item.serviceLineName}</Select.Option>);
        });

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
                                <Form.Item label={`${columnServiceLineName}:`}>
                                    <Select style={{ width: 200 }} onChange={serviceLineId => this.setState({ serviceLineId })} defaultValue={0}>
                                        {selectList}
                                    </Select>
                                </Form.Item>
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
                                <FormItem label="" style={{ float: 'right' }}>
                                    {' '}
                                    <Button type="secondary" onClick={() => this.openAppDialog()}>
                                        {' '}{create}{' '}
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
                              <Column title={columnAppName} dataIndex="appName" />
                              <Column title={columnServiceLineName} dataIndex="serviceLineName" />
                              <Column title={columnServiceName} dataIndex="serviceName" />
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
                              <Column title={columnCreateTime} dataIndex="gmtCreate" />
                              <Column title={columnModifiedTime} dataIndex="gmtModified" />
                              <Column
                                title={operation}
                                align="center"
                                cell={(value, index, record) => {
                                    let app = {};
                                    app.id = record.id;
                                    app.serviceLineName = record.serviceLineName;
                                    app.appName = record.appName;
                                    app.serviceName = record.serviceName;
                                    if (record.serviceLineId > 0) {
                                        app.serviceLineId = record.serviceLineId;
                                    }
                                    return (
                                        <div>
                                            <a onClick={() => this.editAppTemplate(app)} style={{ marginRight: 5 }}>
                                                {editTemplate}
                                            </a>
                                            <a onClick={() => this.openEditAppDialog(app)} style={{ marginRight: 5 }}>
                                                {editLabel}
                                            </a>
                                            <a onClick={() => this.deleteApp(app)} style={{ marginRight: 5 }}>
                                                {deleteLabel}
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
                                  this.setState({ currentPage }, () => this.queryAppList())
                              }
                            />
                        </div>
                    )}
                </Loading>
                <EditAppDialog
                  ref={this.editAppDialog}
                  serviceLines={serviceLines}
                  openLoading={() => this.openLoading()}
                  closeLoading={() => this.closeLoading()}
                  queryAppList={() => this.setState({ currentPage }, () => this.queryAppList())}
                />
                <AppTemplateDialog ref={this.appTemplateEditDialog} />
            </div>
        );
    }
}

export default AppList;