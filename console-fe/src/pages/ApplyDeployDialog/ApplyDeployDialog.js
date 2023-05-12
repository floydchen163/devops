import React from 'react';
import { Button, ConfigProvider, Dialog, Form, Icon, Input, Select } from '@alifd/next';
import PropTypes from 'prop-types';
import { request } from '../../globalLib';

@ConfigProvider.config
class ApplyDeployDialog extends React.Component {

    static displayName = 'ApplyDeployDialog';

    constructor(props) {
        super(props);
        this.state = {
            dialogVisible: false,
            deployInfo: {},
            imageVersions: {},
            errors: {},
            detail: '',
        };
    }

    show(_deployInfo = {}) {
        let deployInfo = _deployInfo;
        let imageVersion = deployInfo.imageVersion;
        this.fetchImageVersions(imageVersion);
        this.setState({ deployInfo, dialogVisible: true, errors: {}, detail: '' });
    }

    getFormItemLayout = () => ({
        labelCol: { span: 6 },
        wrapperCol: { span: 14 },
    });

    fetchImageVersions = (version) => {
        let images = version.split(':');
        let a = images[0];
        let idx = a.indexOf('/');
        let appImagePath = a.substr(idx + 1);
        let params = [
            `appName=${appImagePath}`,
        ];
        request({
            url: `/ops/harbor/appInfo?${params.join('&')}`,
            method: 'GET',
            success: res => {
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

    showError = (res) => {
        const { errors } = this.state;
        this.setState({
            errors: Object.assign(errors, res, {})
        });
    }

    onConfirm = () => {
        const { deployInfo } = this.state;
        console.log(JSON.stringify(deployInfo));

        request({
            method: 'POST',
            dataType: 'json',
            url: '/ops/deploy/apply',
            data: deployInfo,
            success: (res) => {
                if (!res.success) {
                    this.showError(res);
                    return;
                }

                this.hide();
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
        const { dialogVisible, deployInfo, errors, imageVersions } = this.state;
        const { locale = {} } = this.props;
        const {
            helpTip,
            appLabel,
            appVersionLabel,
            deployDescLabel,
            replicasLabel,
            descPlaceHolder,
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
                      label={`${appLabel}:`}
                    >
                        <Input value={deployInfo.appName} onChange={appName => this.fieldValueChange({ appName })} disabled />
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
                <Form.Item
                  {...formItemLayout}
                  label={`${replicasLabel}:`}
                  required
                >
                    <Select value={deployInfo.replicas} style={{ width: 200 }} onChange={replicas => this.fieldValueChange({ replicas })}>
                        <Select.Option value={'-1'}>不变</Select.Option>
                        <Select.Option value={'1'}>1</Select.Option>
                        <Select.Option value={'2'}>2</Select.Option>
                        <Select.Option value={'3'}>3</Select.Option>
                        <Select.Option value={'4'}>4</Select.Option>
                        <Select.Option value={'5'}>5</Select.Option>
                        <Select.Option value={'6'}>6</Select.Option>
                        <Select.Option value={'7'}>7</Select.Option>
                        <Select.Option value={'8'}>8</Select.Option>
                    </Select>
                </Form.Item>
                <Form.Item
                  {...formItemLayout}
                  required
                  label={`${deployDescLabel}:`}
                >
                    <Input.TextArea
                      htmlType={'text'}
                      multiple
                      rows={5}
                      value={deployInfo.description}
                      placeholder={descPlaceHolder}
                      onChange={description => this.fieldValueChange({ description })}
                    />
                </Form.Item>
            </Dialog>
        );
    }
}

export default ApplyDeployDialog;