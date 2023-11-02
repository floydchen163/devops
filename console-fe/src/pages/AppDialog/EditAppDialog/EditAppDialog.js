import React from 'react';
import { ConfigProvider, Dialog, Form, Icon, Input, Select } from '@alifd/next';
import PropTypes from 'prop-types';
import { request } from '../../../globalLib';

@ConfigProvider.config
class EditAppDialog extends React.Component {
    static displayName = 'EditAppDialog';
    static propTypes = {
        queryAppList: PropTypes.func,
        locale: PropTypes.object,
    };

    constructor(props) {
        super(props);
        this.state = {
            isCreate: false,
            dialogVisible: false,
            app: {},
            errors: {},
            serviceLines: [],
        };
    }

    componentDidMount() {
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

    show(_app = {}) {
        let app = _app;
        let isCreate = (app.id === undefined || app.id == null);
        let errors = {};
        this.setState({ dialogVisible: true, app, isCreate, errors });
    }

    hide() {
        this.setState({ dialogVisible: false });
        this.props.queryAppList();
    }

    getFormItemLayout = () => ({
        labelCol: { span: 6 },
        wrapperCol: { span: 14 },
    });

    fieldValueChange = (e) => {
        const { app = {} } = this.state;
        this.setState({
            app: Object.assign({}, app, e),
        });
    }

    showError = (res) => {
        const { errors } = this.state;
        this.setState({
            errors: Object.assign(errors, res, {})
        });
    }

    onConfirm = () => {
        const { isCreate, app } = this.state;
        let url = '';
        if (isCreate) {
            url = 'ops/app/add';
        } else {
            url = 'ops/app/modify';
        }
        request({
            method: 'POST',
            url,
            data: app,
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
        const { isCreate, dialogVisible, app, serviceLines, errors } = this.state;
        const { locale = {} } = this.props;
        const {
            modifyApp,
            appNameLabel,
            serviceLineLabel,
            serviceNameLabel,
            serviceNamePlaceHolder,
            createApp,
        } = locale;

        const helpTip = (
            <span>
            <Icon
              type="help"
              size="large"
              style={{ color: '#1DC11D', marginRight: 10, verticalAlign: 'middle' }}
            />
                {isCreate ? createApp : modifyApp}
            </span>
        );

        let selectList = [];
        serviceLines.forEach(item => {
            selectList.push(<Select.Option value={item.id} key={item.id}>{item.serviceLineName}</Select.Option>);
        });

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
                      label={`${appNameLabel}:`}
                    >
                        <Input value={app.appName} onChange={appName => this.fieldValueChange({ appName })} disabled={!isCreate} />
                    </Form.Item>
                </Form>
                <Form>
                    <Form.Item
                      {...formItemLayout}
                      required
                      label={`${serviceLineLabel}:`}
                    >
                        <Select style={{ width: 300 }} value={app.serviceLineId} onChange={serviceLineId => this.fieldValueChange({ serviceLineId })} >
                            {selectList}
                        </Select>
                    </Form.Item>
                </Form>
                <Form>
                    <Form.Item
                      {...formItemLayout}
                      label={`${serviceNameLabel}:`}
                    >
                        <Input value={app.serviceName} placeholder={serviceNamePlaceHolder} onChange={serviceName => this.fieldValueChange({ serviceName })} />
                    </Form.Item>
                </Form>
            </Dialog>
        );
    }
}

export default EditAppDialog;