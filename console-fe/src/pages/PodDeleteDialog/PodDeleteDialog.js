import {
    Button,
    ConfigProvider,
    Dialog,
    Form,
    Icon,
    Input
} from '@alifd/next';
import React from 'react';
import PropTypes from 'prop-types';
import { request } from '../../globalLib';

@ConfigProvider.config
class PodDeleteDialog extends React.Component {
    static displayName = 'PodDeleteDialog';

    static propTypes = {
        queryDeployDetail: PropTypes.func,
        locale: PropTypes.object,
    };

    constructor(props) {
        super(props);
        this.state = {
            dialogVisible: false,
            info: {},
            buttonDisabled: true,
            errors: {},
        };
    }

    getFormItemLayout = () => ({
        labelCol: { span: 6 },
        wrapperCol: { span: 14 },
    });

    show(_info = {}) {
        let info = _info;
        this.setState({ info, dialogVisible: true });
    }

    showError = (res) => {
        const { errors } = this.state;
        this.setState({
            errors: Object.assign(errors, res, {})
        });
    }

    onConfirm = () => {
        const { info } = this.state;
        let appName = info.appName;
        let podName = info.podName;
        request({
            url: '/ops/kubephere/pod/delete/' + appName + '/' + podName,
            method: 'DELETE',
            success: (res) => {
                if (!res.success) {
                    this.showError(res);
                    return;
                }

                this.props.queryDeployDetail();
                this.hide();
            },
            error: (res) => {
                this.showError(res);
                this.setState({ info: {} });
            }
        });
    }

    hide = () => {
        this.setState({ dialogVisible: false });
    }

    fieldValueChange = (e) => {
        const { info = {} } = this.state;
        let podName = info.podName;
        if (podName == e.podName) {
            this.setState({ buttonDisabled: false });
        } else {
            this.setState({ buttonDisabled: true });
        }
    }

    render() {
        const formItemLayout = this.getFormItemLayout();
        const { dialogVisible, info, buttonDisabled, errors } = this.state;
        const { locale = {} } = this.props;

        const {
            podDeleteConfirmLabel,
            podDeleteCancelLabel,
            podLabel,
        } = locale;

        let podName = info.podName;
        const helpTip = (
            <span>
            <Icon
              type="help"
              size="large"
              style={{ color: '#1DC11D', marginRight: 10, verticalAlign: 'middle' }}
            />
                {podName}
            </span>
        );

        const footer = (
            <div className={'next-dialog-right'}>
                <Button className={'next-btn next-medium next-btn-primary next-dialog-btn'} onClick={() => this.setState({ info }, this.onConfirm())} disabled={buttonDisabled}>{podDeleteConfirmLabel}</Button>
                <Button className={'next-btn next-medium next-btn-normal  next-dialog-btn'} onClick={() => this.hide()}>{podDeleteCancelLabel}</Button>
            </div>
        );

        return (
            <Dialog
              className="service-detail-edit-dialog"
              style={{ width: 400 }}
              title={helpTip}
              visible={dialogVisible}
              footerAlign="right"
              footer={footer}
              onCancel={() => this.hide()}
              onClose={() => this.hide()}
            >
                <div style={{ textAlign: 'center' }} ><span style={{ color: 'red' }} >{ errors.msg }</span></div>
                <Form>
                    <Form.Item
                      {...formItemLayout}
                      required
                      label={`${podLabel}:`}
                    >
                        <Input onChange={podName => this.fieldValueChange({ podName })} />
                    </Form.Item>
                </Form>
            </Dialog>
        );
    }
}

export default PodDeleteDialog;