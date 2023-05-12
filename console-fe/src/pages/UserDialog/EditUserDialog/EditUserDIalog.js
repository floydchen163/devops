import React from 'react';
import { Button, ConfigProvider, Dialog, Form, Icon, Input, Select } from '@alifd/next';
import PropTypes from 'prop-types';
import { request } from '../../../globalLib';

@ConfigProvider.config
class EditUserDialog extends React.Component {
    static displayName = 'EditUserDialog';
    static propTypes = {
        queryUserList: PropTypes.func,
        locale: PropTypes.object,
    };

    constructor(props) {
        super(props);
        this.state = {
            isCreate: false,
            dialogVisible: false,
            user: {},
            roles: [],
            serviceLines: [],
            errors: {},
            detail: '',
        };
    }

    componentDidMount() {
        this.queryRoles();
        this.queryServiceLines();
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

    queryRoles = () => {
        request({
            url: '/ops/user/roles',
            method: 'GET',
            success: (res) => {
                if (!res.success) {
                    return;
                }

                let roles = res.data;
                this.setState({
                    roles,
                });
            },
            error: () =>
                this.setState({
                    roles: [],
                }),
        });
    }

    show(_user = {}) {
        let user = _user;
        let isCreate = (user.id === undefined || user.id == null);
        let errors = {};
        let detail = '';
        this.setState({ dialogVisible: true, user, isCreate, errors, detail });
    }

    hide() {
        this.setState({ dialogVisible: false });
        this.props.queryUserList();
    }

    getFormItemLayout = () => ({
        labelCol: { span: 6 },
        wrapperCol: { span: 14 },
    });

    fieldValueChange = (e) => {
        const { user = {} } = this.state;
        this.setState({
            user: Object.assign({}, user, e),
        });
    }

    showError = (res) => {
        const { errors } = this.state;
        this.setState({
            errors: Object.assign(errors, res, {})
        });
    }

    onConfirm = () => {
        const { isCreate, user } = this.state;
        let url = '';
        if (isCreate) {
            url = 'ops/user/add';
        } else {
            url = 'ops/user/modify';
        }
        request({
            method: 'POST',
            url,
            data: user,
            dataType: 'json',
            beforeSend: () => this.setState({ loading: true }),
            success: res => {
                if (!res.success) {
                    this.showError(res);
                    return;
                }

                this.hide();
            },
            error: res => {
                this.showError(res);
            },
            complete: () => {
                this.setState({ loading: false });
            },
        });
    }

    render() {
        const formItemLayout = this.getFormItemLayout();
        const { isCreate, dialogVisible, user, roles, errors, serviceLines } = this.state;
        const { locale = {} } = this.props;
        const {
            createUser,
            modifyUser,
            roleLabel,
            serviceLineLabel,
            userNameLabel,
            userNamePlaceholder,
            realNameLabel,
            realNamePlaceholder,
            passwordLabel,
            passwordPlaceholder,
        } = locale;

        const helpTip = (
            <span>
            <Icon
              type="help"
              size="large"
              style={{ color: '#1DC11D', marginRight: 10, verticalAlign: 'middle' }}
            />
                {isCreate ? createUser : modifyUser}
            </span>
        );

        let selectList = [];
        roles.forEach(item => {
            selectList.push(<Select.Option value={item.id} key={item.id}>{item.roleName}</Select.Option>);
        });

        let selectServiceLines = [];
        serviceLines.forEach(item => {
            selectServiceLines.push(<Select.Option value={item.id} key={item.id}>{item.serviceLineName}</Select.Option>);
        });

        const passwordEle = (
            <Form>
                <Form.Item
                  required
                  {...formItemLayout}
                  label={`${passwordLabel}:`}
                >
                    <Input value={user.password} placeholder={passwordPlaceholder} onChange={password => this.fieldValueChange({ password })} />
                </Form.Item>
            </Form>
        );

        return (
            <Dialog
              className="service-detail-edit-dialog"
              style={{ width: 600 }}
              title={helpTip}
              visible={dialogVisible}
              footerAlign="center"
              onOk={() => this.onConfirm()}
              onCancel={() => this.hide()}
              onClose={() => this.hide()}
            >
                <div style={{ textAlign: 'center' }} ><span style={{ color: 'red' }} >{ errors.msg }</span></div>
                <Form>
                    <Form.Item
                      {...formItemLayout}
                      required
                      label={`${userNameLabel}:`}
                    >
                        <Input value={user.userName} placeholder={userNamePlaceholder} onChange={userName => this.fieldValueChange({ userName })} disabled={!isCreate} />
                    </Form.Item>
                </Form>
                <Form>
                    <Form.Item
                      {...formItemLayout}
                      required
                      label={`${realNameLabel}:`}
                    >
                        <Input value={user.realName} placeholder={realNamePlaceholder} onChange={realName => this.fieldValueChange({ realName })} />
                    </Form.Item>
                </Form>
                {isCreate ? passwordEle : ''}
                <Form.Item
                  {...formItemLayout}
                  required
                  label={`${roleLabel}:`}
                >
                    <Select value={user.roleId} style={{ width: 200 }} onChange={roleId => this.fieldValueChange({ roleId })} >
                        {selectList}
                    </Select>
                </Form.Item>
                <Form.Item
                  {...formItemLayout}
                  required
                  label={`${serviceLineLabel}:`}
                >
                    <Select value={user.serviceLineIds} style={{ width: 300 }} onChange={serviceLineIds => this.fieldValueChange({ serviceLineIds })} mode={'multiple'}>
                        {selectServiceLines}
                    </Select>
                </Form.Item>
            </Dialog>
        );
    }
}

export default EditUserDialog;