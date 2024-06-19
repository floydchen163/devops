import React from 'react';
import PropTypes from 'prop-types';
import { request } from '../../globalLib';
import './UserList.scss';
import EditUserDialog from '../UserDialog/EditUserDialog';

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
} from '@alifd/next';

const FormItem = Form.Item;
const { Row, Col } = Grid;
const { Column } = Table;

@ConfigProvider.config
class UserList extends React.Component {

    static displayName = 'UserList';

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
            userNameInput: '',
            dataSource: [],
        };
        this.field = new Field(this);
        this.editUserDialog = React.createRef();
    }

    componentDidMount() {
        this.queryUserList();
    }

    changeUserStatus = (record) => {
        let userStatus = record.status;
        let realName = record.realName;
        const {
            lockUserStatusTip,
            unlockUserStatusTip,
            userStatusChangePrompt
        } = this.props.locale;

        let showContent = '';
        if (userStatus == 1) {
            showContent = lockUserStatusTip + realName;
        } else {
            showContent = unlockUserStatusTip + realName;
        }

        let changedStatus = userStatus == 1 ? 2 : 1;

        Dialog.confirm({
            title: userStatusChangePrompt,
            content: showContent,
            onOk: () => {
                request({
                    url: `ops/user/changeStatus?id=${record.id}&status=${changedStatus}`,
                    method: 'GET',
                    success: (res) => {
                        if (!res.success) {
                            Message.error(res.msg);
                            return;
                        }

                        this.queryUserList();
                    },
                    error: (e) => {
                        Message.error(e);
                    }
                });
            },
        });
    }

    deleteUser = (record) => {
        const { deletePrompt, deleteConfirm } = this.props.locale;
        const parameter = [
            `id=${record.id}`,
        ];
        let deleteContent = deleteConfirm + record.userName;
        Dialog.confirm({
            title: deletePrompt,
            content: deleteContent,
            onOk: () => {
                request({
                    url: `ops/user/delete?${parameter.join('&')}`,
                    method: 'GET',
                    success: (res) => {
                        if (!res.success) {
                            Message.error(res.msg);
                            return;
                        }

                        this.queryUserList();
                    },

                    error: (e) => {
                        Message.error(e);
                    }
                });
            },
        });
    }

    openUserDialog = () => {
        let user = {};
        this.editUserDialog.current.getInstance().show(user);
    }

    openEditUserDialog = (record) => {
        try {
            let user = record;
            this.editUserDialog.current.getInstance().show(user);
        } catch (error) {}
    }

    queryUserList() {
        const { currentPage, pageSize, userNameInput } = this.state;
        let data = {};
        data.pageNum = currentPage;
        data.pageSize = pageSize;
        data.userName = userNameInput;
        request({
            url: 'ops/user/list',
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

    rowColor = row => {
        let userStatus = row.status;
        return ({ className: userStatus != 1 ? 'red' : '' });
    }

    render() {
        const { locale = {} } = this.props;
        const {
            userManager,
            userNameLabel,
            userNamePlaceholder,
            query,
            pubNoData,
            columnUserName,
            columnRealName,
            columnRoleName,
            columnCreateTime,
            create,
            operation,
            deleteLabel,
            editLabel,
            lockUserStatusLabel,
            unlockUserStatusLabel,
            userStatusLabel,
        } = locale;

        const { userNameInput, currentPage } = this.state;
        const { init, getValue } = this.field;
        this.init = init;
        this.getValue = getValue;
        return (
            <div className="main-container user-management">
                <Loading shape="flower" style={{ position: 'relative', width: '100%', }} visible={this.state.loading} tip="Loading..." color="#333">
                    <h3 className="page-title">
                        <span className="title-item">{userManager}</span>
                    </h3>
                    <Row className="demo-row" style={{ marginBottom: 10, padding: 0, }}>
                        <Col span="24">
                            <Form inline field={this.field}>
                                <FormItem label={userNameLabel}>
                                    <Input
                                      placeholder={userNamePlaceholder}
                                      style={{ width: 200 }}
                                      value={userNameInput}
                                      onChange={userNameInput => this.setState({ userNameInput })}
                                      onPressEnter={() => this.setState({ currentPage: 1 },
                                          () => this.queryUserList())}
                                    />
                                </FormItem>
                                <FormItem label="">
                                    <Button
                                      type="primary"
                                      onClick={() => this.setState({ currentPage: 1 },
                                          () => this.queryUserList())}
                                      style={{ marginRight: 10 }}
                                    >
                                        {query}
                                    </Button>
                                </FormItem>
                                <FormItem label="" style={{ float: 'right' }}>
                                    {' '}
                                    <Button type="secondary" onClick={() => this.openUserDialog()}>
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
                            rowProps={row => this.rowColor(row)}
                          >
                              <Column title={columnUserName} dataIndex="userName" />
                              <Column title={columnRealName} dataIndex="realName" />
                              <Column title={columnRoleName} dataIndex="roleName" />
                              <Column
                                title={userStatusLabel}
                                cell={(value, index, record) => {
                                    let userStatus = record.status;
                                    let showStatus = (userStatus !== undefined && userStatus == 1) ? unlockUserStatusLabel : lockUserStatusLabel;
                                    return (
                                        <div>{showStatus}</div>
                                    );
                                }}
                              />
                              <Column title={columnCreateTime} dataIndex="gmtCreate" />
                              <Column
                                title={operation}
                                align="center"
                                cell={(value, index, record) => {
                                    let userStatus = record.status;
                                    let showStatus = (userStatus !== undefined && userStatus == 1) ? lockUserStatusLabel : unlockUserStatusLabel;
                                    return (
                                        <div>
                                            <a onClick={() => this.openEditUserDialog(record)} style={{ marginRight: 5 }}>
                                                {editLabel}
                                            </a>
                                            <a onClick={() => this.deleteUser(record)} style={{ marginRight: 5 }}>
                                                {deleteLabel}
                                            </a>
                                            <a onClick={() => this.changeUserStatus(record)} style={{ marginRight: 5 }}>
                                                {showStatus}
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
                                  this.setState({ currentPage }, () => this.queryUserList())
                              }
                            />
                        </div>
                    )}
                </Loading>
                <EditUserDialog
                  ref={this.editUserDialog}
                  openLoading={() => this.openLoading()}
                  closeLoading={() => this.closeLoading()}
                  queryUserList={() => this.setState({ currentPage }, () => this.queryUserList())}
                />
            </div>
        );
    }
}

export default UserList;