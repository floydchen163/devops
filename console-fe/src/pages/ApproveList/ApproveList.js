import React from 'react';
import PropTypes from 'prop-types';
import { request } from '../../globalLib';
import './ApproveList.scss';
import { isJsonString } from '../../utils/nacosutil';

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
    ConfigProvider,
    Select,
    DatePicker2,
} from '@alifd/next';
import RejectDialog from '../RejectDialog';
import ViewDeployDialog from '../ViewDeployDialog';
import LogDialog from '../LogDialog';
import DeployNodeDialog from '../DeployDialog/DeployNodeDialog';

const FormItem = Form.Item;
const { Row, Col } = Grid;
const { Column } = Table;

const { token = '{}' } = localStorage;
const { roleName } = isJsonString(token) ? JSON.parse(token).data || {} : {};

@ConfigProvider.config
class ApproveList extends React.Component {

    static displayName = 'ApproveList';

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
            appNameInput: '',
            fromDate: '',
            endDate: '',
            statusInput: -1,
            dataSource: [],
        };
        this.field = new Field(this);
        this.rejectDialog = React.createRef();
        this.viewDialog = React.createRef();
        this.viewLogDialog = React.createRef();
    }

    componentDidMount() {
        this.queryDeployList();
    }

    getShortImagePath = (image) => {
        let idx = image.indexOf('/');
        if (idx != -1) {
            image = image.substr(idx + 1);
        }
        return image;
    }

    queryDeployList() {
        const { currentPage, pageSize, appNameInput, statusInput, fromDate, endDate } = this.state;
        let data = {};
        data.pageNum = currentPage;
        data.pageSize = pageSize;
        data.appName = appNameInput;
        data.status = statusInput;
        data.fromDate = fromDate;
        data.endDate = endDate;
        request({
            url: 'ops/deploy/approveSearch',
            method: 'POST',
            dataType: 'json',
            data,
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

    viewLog = (record) => {
        let info = {};
        info.appName = record.appName;
        info.applyId = record.id;
        this.viewLogDialog.current.getInstance().show(info);
    }

    agreeRecord = record => {
        const { recordPrompt, agreeContentPrompt } = this.props.locale;
        let id = record.id;
        const params = [
            `id=${id}`,
        ];
        Dialog.confirm({
            title: recordPrompt,
            content: agreeContentPrompt,

            onOk: () => {
                request({
                    method: 'GET',
                    url: `ops/deploy/approve?${params.join('&')}`,
                    success: res => {
                        if (!res.success) {
                            Dialog.error({
                                title: '错误提示',
                                content: res.msg,
                            });
                            return;
                        }
                        this.queryDeployList();
                    },

                    error: res => {
                        Dialog.error({
                            title: '错误提示',
                            content: res.msg,
                        });
                    }
                });
            }
        });
    }

    rejectRecord = record => {
        let id = record.id;
        this.rejectDialog.current.getInstance().show(id);
    }

    viewRecord = record => {
        let deployInfo = {};
        deployInfo.id = record.id;
        deployInfo.description = record.description;
        deployInfo.rejectReason = record.rejectReason;
        this.viewDialog.current.getInstance().show(deployInfo);
    }

    closeRecord = record => {
        const { closeRecordPrompt, contentPrompt } = this.props.locale;
        let id = record.id;
        const params = [
            `id=${id}`,
        ];
        Dialog.confirm({
            title: closeRecordPrompt,
            content: contentPrompt,

            onOk: () => {
                request({
                    method: 'GET',
                    url: `ops/deploy/close?${params.join('&')}`,
                    success: res => {
                        if (!res.success) {
                            Dialog.error({
                                title: '错误提示',
                                content: res.msg,
                            });
                            return;
                        }
                        this.queryDeployList();
                    },

                    error: res => {
                        Dialog.error({
                            title: '错误提示',
                            content: res.msg,
                        });
                    }
                });
            }
        });
    }

    rangePickerChange = (date, dateStr) => {
        let fromDate = '';
        let endDate = '';
        if (dateStr.length > 1) {
            fromDate = dateStr[0];
            endDate = dateStr[1];
        } else {
            fromDate = '';
            endDate = '';
        }

        this.setState({ fromDate, endDate });
    }

    render() {
        const { locale = {} } = this.props;
        const {
            appNameLabel,
            appNamePlaceholder,
            query,
            statusLabel,
            columnAppName,
            pubNoData,
            operation,
            agreeLabel,
            rejectLabel,
            viewLabel,
            myDeployListLabel,
            columnImageVersion,
            columnReplicasLabel,
            columnStatusLabel,
            columnUpdateTime,
            columnApplyName,
            columnApprovalName,
            dateChooseLabel,
            viewLogLabel,
            closeLabel,
        } = locale;

        const { appNameInput, statusInput, currentPage } = this.state;
        const { init, getValue } = this.field;
        this.init = init;
        this.getValue = getValue;
        const { RangePicker } = DatePicker2;
        return (
            <div className="main-container deploy-management">
                <Loading shape="flower" style={{ position: 'relative', width: '100%', }} visible={this.state.loading} tip="Loading..." color="#333">
                    <h3 className="page-title">
                        <span className="title-item">{myDeployListLabel}</span>
                    </h3>
                    <Row className="demo-row" style={{ marginBottom: 10, padding: 0, }}>
                        <Col span="24">
                            <Form inline field={this.field}>
                                <FormItem label={appNameLabel}>
                                    <Input
                                      placeholder={appNamePlaceholder}
                                      style={{ width: 200 }}
                                      value={appNameInput}
                                      onChange={appNameInput => this.setState({ appNameInput })}
                                      onPressEnter={() => this.setState({ currentPage: 1 },
                                          () => this.queryDeployList())}
                                    />
                                </FormItem>
                                <FormItem label={statusLabel}>
                                    <Select value={statusInput} onChange={statusInput => this.setState({ statusInput })}>
                                        <Select.Option value={-1}>全部</Select.Option>
                                        <Select.Option value={1}>申请</Select.Option>
                                        <Select.Option value={2}>批准</Select.Option>
                                        <Select.Option value={3}>拒绝</Select.Option>
                                        <Select.Option value={4}>取消</Select.Option>
                                        <Select.Option value={5}>关闭</Select.Option>
                                        <Select.Option value={6}>失败</Select.Option>
                                        <Select.Option value={7}>发布中</Select.Option>
                                    </Select>
                                </FormItem>
                                <FormItem label={dateChooseLabel}>
                                    <RangePicker onChange={this.rangePickerChange} />
                                </FormItem>
                                <FormItem label="">
                                    <Button
                                      type="primary"
                                      onClick={() => this.setState({ currentPage: 1 },
                                          () => this.queryDeployList())}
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
                                <Column title={columnAppName} dataIndex="appName" />
                                <Column
                                  title={columnImageVersion}
                                  cell={(value, index, record) => {
                                      let from = this.getShortImagePath(record.currentImageVersion);
                                      let to = this.getShortImagePath(record.imageVersion);
                                      return (
                                          <div>
                                              {from}
                                              <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" fill="currentColor" className="bi-arrow-right" viewBox="0 -4 16 16">
                                                  <path fillRule="evenodd" d="M1 8a.5.5 0 0 1 .5-.5h11.793l-3.147-3.146a.5.5 0 0 1 .708-.708l4 4a.5.5 0 0 1 0 .708l-4 4a.5.5 0 0 1-.708-.708L13.293 8.5H1.5A.5.5 0 0 1 1 8z" />
                                              </svg>
                                              {to}
                                          </div>
                                      );
                                  }}
                                />

                                <Column
                                  title={columnReplicasLabel}
                                  cell={(value, index, record) => {
                                      let from = record.currentReplicas;
                                      let to = record.replicas;
                                      let showFrom = '';
                                      let showTo = '';
                                      if (to == -1) {
                                          showFrom = from;
                                          showTo = from;
                                      } else {
                                          showFrom = from;
                                          showTo = to;
                                      }
                                      return (
                                          <div>
                                              {showFrom}
                                              <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" fill="currentColor" className="bi-arrow-right" viewBox="0 -4 16 16">
                                                  <path fillRule="evenodd" d="M1 8a.5.5 0 0 1 .5-.5h11.793l-3.147-3.146a.5.5 0 0 1 .708-.708l4 4a.5.5 0 0 1 0 .708l-4 4a.5.5 0 0 1-.708-.708L13.293 8.5H1.5A.5.5 0 0 1 1 8z" />
                                              </svg>
                                              {showTo}
                                          </div>
                                      );
                                    }}
                                />

                                <Column title={columnApplyName} dataIndex="applyName" />
                                <Column title={columnApprovalName} dataIndex="approvalName" />
                                <Column
                                  title={columnStatusLabel}
                                  cell={(value, index, record) => {
                                      let statusShow = record.statusShow;
                                      let status = record.status;
                                      if (status == 6) {
                                          statusShow = <font color="red">{statusShow}</font>;
                                      } else {
                                          statusShow = <span>{statusShow}</span>;
                                      }
                                      return (
                                          <div>{statusShow}</div>
                                      );
                                  }
                                  }
                                />

                                <Column title={columnUpdateTime} dataIndex="lastModified" />
                                <Column
                                  title={operation}
                                  align="center"
                                  cell={(value, index, record) => {
                                      let status = record.status;
                                      let ops = [];
                                      ops.push(
                                          <a onClick={() => this.viewRecord(record)} style={{ marginRight: 5 }} key={record.id + '-view'}>
                                              {viewLabel}
                                          </a>
                                      );
                                      if (status == 5 || status == 6 || status == 7) {
                                          ops.push(
                                              <a onClick={() => this.viewLog(record)} style={{ marginRight: 5 }} key={record.id + '-log'}>
                                                  {viewLogLabel}
                                              </a>
                                          );
                                      } else {
                                          ops.push(
                                              <span style={{ marginRight: 5 }} key={record.id + '-log'}>
                                                  {viewLogLabel}
                                              </span>
                                          );
                                      }

                                      if (status == 1) {
                                          ops.push(
                                              <a onClick={() => this.agreeRecord(record)} style={{ marginRight: 5 }} key={record.id + '-agree'}>
                                                  {agreeLabel}
                                              </a>
                                          );
                                          ops.push(
                                              <a onClick={() => this.rejectRecord(record)} style={{ marginRight: 5 }} key={record.id + '-reject'}>
                                                  {rejectLabel}
                                              </a>
                                          );
                                          ops.push(
                                              <span style={{ marginRight: 5 }} key={record.id + '-delete'}>
                                                  {closeLabel}
                                              </span>
                                          );
                                      } else {
                                          ops.push(
                                              <span style={{ marginRight: 5 }} key={record.id + '-agree'}>
                                                  {agreeLabel}
                                              </span>
                                          );
                                          ops.push(
                                              <span style={{ marginRight: 5 }} key={record.id + '-reject'}>
                                                  {rejectLabel}
                                              </span>
                                          );
                                          if ((status == 2 || status == 6) && 'ADMIN' == roleName) {
                                              ops.push(
                                                  <a onClick={() => this.closeRecord(record)} style={{ marginRight: 5 }} key={record.id + '-delete'}>
                                                      {closeLabel}
                                                  </a>
                                              );
                                          } else {
                                              ops.push(
                                                  <span style={{ marginRight: 5 }} key={record.id + '-delete'}>{closeLabel}</span>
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
                                  this.setState({ currentPage }, () => this.queryDeployList())
                              }
                            />
                        </div>
                    )}
                </Loading>
                <RejectDialog
                  ref={this.rejectDialog}
                  queryDeployList={() => this.setState({ currentPage }, () => this.queryDeployList())}
                />
                <ViewDeployDialog
                  ref={this.viewDialog}
                />
                <DeployNodeDialog ref={this.viewLogDialog} />
            </div>
        );
    }
}

export default ApproveList;