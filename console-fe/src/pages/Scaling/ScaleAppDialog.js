import React from 'react';
import {
    Button,
    ConfigProvider,
    Dialog,
    Form,
    Icon,
    Input,
    Select
} from '@alifd/next';
import PropTypes from 'prop-types';
import { request } from '../../globalLib';

@ConfigProvider.config
class ScaleAppDialog extends React.Component {

    static displayName = 'ScaleAppDialog';
    static propTypes = {
        locale: PropTypes.object,
    };

    constructor(props) {
        super(props);
        this.state = {
            app: {},
            dialogVisible: false,
        };
    }

    show = (_app = {}) => {
        let app = _app;
        this.setState({ app, dialogVisible: true });

    }

    hide = () => {
        this.setState({ dialogVisible: false });
    }

    onConfirm = () => {
        const { app } = this.state;
        let url = '/ops/kubephere/deploy';
        request(
            {
                method: 'POST',
                url,
                data: app,
                dataType: 'json',
                success: res => {
                    this.hide();
                    if (!res.success) {
                        Dialog.alert({
                            title: '提示',
                            content: res.msg,
                        });
                    }
                },
                error: res => {
                    Dialog.alert({
                        title: '提示',
                        content: res,
                    });
                },
            }
        );
    }

    fieldValueChange = (e) => {
        const { app = {} } = this.state;
        this.setState({
            app: Object.assign({}, app, e),
        });
    }

    getFormItemLayout = () => ({
        labelCol: { span: 6 },
        wrapperCol: { span: 14 },
    });

    render() {
        const formItemLayout = this.getFormItemLayout();
        const { dialogVisible, app } = this.state;
        const { locale = {} } = this.props;
        const {
            helpTip,
            appLabel,
            replicasLabel,
            replicasPlaceholder,
        } = locale;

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
                <Form>
                    <Form.Item
                      {...formItemLayout}
                      label={`${appLabel}:`}
                    >
                        <Input value={app.appName} onChange={appName => this.fieldValueChange({ appName })} disabled />
                    </Form.Item>

                    <Form.Item
                      {...formItemLayout}
                      label={`${replicasLabel}:`}
                      required
                    >
                        <Input value={app.replicas} placeholder={replicasPlaceholder} onChange={replicas => this.fieldValueChange({ replicas })} />
                    </Form.Item>
                </Form>
            </Dialog>
        );
    }
}

export default ScaleAppDialog;