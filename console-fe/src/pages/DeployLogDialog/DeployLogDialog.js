import React from 'react';
import { ConfigProvider, Dialog, Form, Input, Message, Icon, Button } from '@alifd/next';
import { request } from '../../globalLib';
import PropTypes from 'prop-types';
import './DeployLogDialog.scss';

@ConfigProvider.config
class DeployLogDialog extends React.Component {

    static displayName = 'DeployLogDialog';
    static propTypes = {
        locale: PropTypes.object,
    };

    constructor(props) {
        super(props);
        this.state = {
            logs: '',
            dialogVisible: false,
            containerInfo: {},
            errors: {},
        };
    }

    hide = () => {
        this.setState({
            dialogVisible: false,
        });
    }

    fetchLogs = () => {
        const { containerInfo } = this.state;
        let data = {};
        data.containerName = containerInfo.containerName;
        data.podName = containerInfo.podName;
        request({
            url: 'ops/kubephere/log',
            method: 'GET',
            data,
            success: (res) => {
                if (!res.success) {
                    Message.error(res.msg);
                    return;
                }

                let msg = res.data;
                msg = msg.replaceAll('\u001b[0;39m', '')
                    .replaceAll('\u001b[31m', '')
                    .replaceAll('\u001b[32m', '')
                    .replaceAll('\u001b[33m', '')
                    .replaceAll('\u001b[34m', '')
                    .replaceAll('\u001b[35m', '')
                    .replaceAll('\u001b[36m', '')
                    .replaceAll('\u001b[37m', '')
                    .replaceAll('\u001b[38m', '')
                    .replaceAll('\u001b[39m', '');

                this.setState({ logs: msg, dialogVisible: true });
            },
            error: (res) => {
                this.setState({ logs: '', errors: {} });
            },
        });
    }

    show(_containerInfo) {
        let container = _containerInfo;
        this.setState({
            containerInfo: container,
        });
        setTimeout(this.fetchLogs, 50);
    }

    getFormItemLayout = () => ({
        labelCol: { span: 0 },
        wrapperCol: { span: 28 },
    });

    render() {
        const formItemLayout = this.getFormItemLayout();
        const { dialogVisible, containerInfo, logs, errors } = this.state;
        let viewLogTipLabel = containerInfo.podName;
        const helpTip = (
            <span>
            <Icon
              type="help"
              size="large"
              style={{ color: '#1DC11D', marginRight: 10, verticalAlign: 'middle' }}
            />
                {viewLogTipLabel}
            </span>
        );

        const footer = (
            <div className={'next-dialog-right'}>
                <Button className={'next-btn next-medium next-btn-help  next-dialog-btn'} onClick={() => this.setState({ containerInfo }, this.fetchLogs())}>刷新日志</Button>
                <Button className={'next-btn next-medium next-btn-normal  next-dialog-btn'} onClick={() => this.hide()}>取消</Button>
            </div>
        );

        return (
            <Dialog
              className="service-detail-edit-dialog"
              style={{ width: 1000 }}
              title={helpTip}
              visible={dialogVisible}
              footerAlign="center"
              footer={footer}
              onCancel={() => this.hide()}
              onClose={() => this.hide()}
            >
                <div style={{ textAlign: 'center' }} ><span style={{ color: 'red' }} >{ errors.msg }</span></div>
                <Form>
                    <Form.Item
                      {...formItemLayout}
                    >
                        <Input.TextArea
                          htmlType={'text'}
                          multiple
                          rows={24}
                          value={logs}
                          disabled
                        />
                    </Form.Item>
                </Form>
            </Dialog>
        );
    }
}

export default DeployLogDialog;