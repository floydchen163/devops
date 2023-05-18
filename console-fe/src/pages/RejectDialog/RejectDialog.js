import { ConfigProvider, Dialog, Form, Icon, Input } from '@alifd/next';
import React from 'react';
import PropTypes from 'prop-types';
import { request } from '../../globalLib';


@ConfigProvider.config
class RejectDialog extends React.Component {
    static displayName = 'RejectDialog';

    static propTypes = {
        locale: PropTypes.object,
        queryDeployList: PropTypes.func,
    };

    constructor(props) {
        super(props);
        this.state = {
            dialogVisible: false,
            rejectReason: '',
            id: 0,
            errors: {},
        };
    }

    getFormItemLayout = () => ({
        labelCol: { span: 6 },
        wrapperCol: { span: 14 },
    });

    onConfirm = () => {
        const { id, rejectReason } = this.state;
        const params = [
            `id=${id}`,
            `rejectReason=${rejectReason}`
        ];
        request({
            method: 'GET',
            url: `ops/deploy/reject?${params.join('&')}`,
            success: res => {
                if (!res.success) {
                    this.showError(res);
                    return;
                }
                this.hide();
                this.props.queryDeployList();
            },

            error: res => {
                this.showError(res);
                this.setState({ rejectReason: '', errors: {} });
            }
        });
    }

    fieldValueChange = (e) => {
        this.setState({
            rejectReason: e.rejectReason,
        });
    }

    showError = (res) => {
        const { errors } = this.state;
        this.setState({
            errors: Object.assign(errors, res, {})
        });
    }

    show = (id) => {
        this.setState({ id, rejectReason: '', dialogVisible: true });
    }

    hide = () => {
        this.setState({ dialogVisible: false });
    }

    render() {
        const { dialogVisible, rejectReason, errors } = this.state;
        const { locale = {} } = this.props;
        const {
            rejectTitleLabel,
            rejectReasonLabel,
        } = locale;

        const helpTip = (
            <span>
            <Icon
              type="help"
              size="large"
              style={{ color: '#1DC11D', marginRight: 10, verticalAlign: 'middle' }}
            />
                {rejectTitleLabel}
            </span>
        );

        const formItemLayout = this.getFormItemLayout();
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
                    label={`${rejectReasonLabel}:`}
                  >
                        <Input.TextArea
                          htmlType={'text'}
                          multiple
                          rows={12}
                          value={rejectReason}
                          onChange={rejectReason => this.fieldValueChange({ rejectReason })}
                        />
                  </Form.Item>
                </Form>
            </Dialog>
        );
    }
}

export default RejectDialog;