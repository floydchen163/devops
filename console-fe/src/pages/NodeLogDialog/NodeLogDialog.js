import React from 'react';
import { ConfigProvider, Dialog, Form, Input, Message, Icon, Button } from '@alifd/next';
import { request } from '../../globalLib';
import PropTypes from 'prop-types';
import './NodeLogDialog.scss';

@ConfigProvider.config
class NodeLogDialog extends React.Component {

    static displayName = 'NodeLogDialog';
    static propTypes = {
        locale: PropTypes.object,
    };

    constructor(props) {
        super(props);
        this.id = props.match.params.logId;
        this.state = {
            logs: '',
            info: {},
            errors: {},
        };
    }

    componentDidMount() {
        this.fetchLogs();
    }

    fetchLogs = () => {
        const { info } = this.state;
        let url = 'ops/deploy/nodeLog?id=' + this.id;
        request({
            url,
            method: 'GET',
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

    getFormItemLayout = () => ({
        labelCol: { span: 0 },
        wrapperCol: { span: 28 },
    });

    hide = () => {
        window.close();
    }

    render() {
        const formItemLayout = this.getFormItemLayout();
        const { locale = {}, logs, errors } = this.state;
        return (
            <div>
                <div style={{ textAlign: 'center' }} ><span style={{ color: 'red' }} >{ errors.msg }</span></div>
                <Form>
                    <Form.Item
                      {...formItemLayout}
                    >
                        <Input.TextArea
                          htmlType={'text'}
                          multiple
                          rows={38}
                          value={logs}
                          disabled
                        />
                    </Form.Item>
                </Form>
                <div className={'next-dialog-right'}>
                    <Button className={'next-btn next-medium next-btn-help  next-dialog-btn'} onClick={() => this.fetchLogs()}>刷新日志</Button>
                    <Button className={'next-btn next-medium next-btn-normal  next-dialog-btn'} onClick={() => this.hide()}>取消</Button>
                </div>
            </div>
        );
    }
}

export default NodeLogDialog;