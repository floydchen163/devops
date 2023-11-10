import React from 'react';
import { ConfigProvider, Dialog, Form, Input, Select } from '@alifd/next';
import { request } from '../../globalLib';
import PropTypes from 'prop-types';

@ConfigProvider.config
class RollbackDialog extends React.Component {

    static displayName = 'RollbackDialog';

    static propTypes = {
        locale: PropTypes.object,
    };

    constructor(props) {
        super(props);
        this.state = {
            dialogVisible: false,
            app: {},
            imageVersions: [],
            deployInfo: {},
            errors: {},
        };
    }

    fetchTags = () => {
        const { app } = this.state;
        const params = [
            `appName=${app.appName}`,
        ];
        request({
            url: `ops/app/getRollbackTags?${params.join('&')}`,
            method: 'GET',
            success: (res) => {
                if (!res.success) {
                    this.showError(res);
                    this.setState({ imageVersions: {} });
                    return;
                }

                this.setState({ imageVersions: res.data });
            },
            error: res => {
                this.showError(res);
                this.setState({ imageVersions: {} });
            },
        });
    }

    show(_app = {}) {
        let app = _app;
        this.setState({ dialogVisible: true, app, errors: {}, imageVersions: [], deployInfo: {} });
        setTimeout(this.fetchTags, 50);
    }

    getFormItemLayout = () => ({
        labelCol: { span: 6 },
        wrapperCol: { span: 14 },
    });

    showError = (res) => {
        const { errors } = this.state;
        this.setState({
            errors: Object.assign(errors, res, {})
        });
    }

    onConfirm = () => {
        const { app, deployInfo } = this.state;
        deployInfo.appName = app.appName;
        deployInfo.replicas = '-1';
        deployInfo.description = '系统回滚';
        console.log(JSON.stringify(deployInfo));
        request({
            method: 'POST',
            dataType: 'json',
            url: 'ops/app/rollback',
            data: deployInfo,
            success: (res) => {
                if (!res.success) {
                    this.showError(res);
                    return;
                }

                this.hide();
                this.props.callback();
            },
            error: (res) => {
                this.showError(res);
                this.setState({ deployInfo: {} });
            }
        });
    }

    hide = () => {
        this.setState({ dialogVisible: false });
    }

    fieldValueChange = (e) => {
        const { deployInfo = {} } = this.state;
        this.setState({
            deployInfo: Object.assign({}, deployInfo, e),
        });
    }

    render() {
        const formItemLayout = this.getFormItemLayout();
        const { dialogVisible, app, errors, imageVersions, deployInfo } = this.state;
        const { locale = {} } = this.props;
        const {
            helpTip,
            appLabel,
            appVersionLabel,
        } = locale;

        let versionArray = [];
        if (imageVersions.tags !== undefined) {
            let tags = imageVersions.tags;
            const name = imageVersions.name;
            let fullName = '192.168.10.31/' + name;

            if (tags && tags.length > 0) {
                tags.forEach(item => {
                    versionArray.push(
                        <Select.Option value={fullName + ':' + item.name} key={item.name}>{item.name + '  '}</Select.Option>
                    );
                });
            }
        }

        let shortImageVersion = '';
        if (deployInfo.imageVersion !== undefined) {
            let images = deployInfo.imageVersion.split(':');
            shortImageVersion = images[0];
            if (images.length > 1) {
                shortImageVersion = images[1];
            }
        }

        return (
            <Dialog
              className="service-detail-edit-dialog"
              style={{ width: 400 }}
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
                      label={`${appLabel}:`}
                    >
                        <Input value={app.appName} onChange={appName => this.fieldValueChange({ appName })} disabled />
                    </Form.Item>
                    <Form.Item
                      {...formItemLayout}
                      label={`${appVersionLabel}:`}
                      required
                    >
                        <Select value={shortImageVersion} style={{ width: 200 }} onChange={imageVersion => this.fieldValueChange({ imageVersion })} >
                            {versionArray}
                        </Select>
                    </Form.Item>
                </Form>
            </Dialog>
        );
    }
}

export default RollbackDialog;