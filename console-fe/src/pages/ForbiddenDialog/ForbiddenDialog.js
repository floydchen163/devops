import React from 'react';
import { ConfigProvider, Dialog, Form, Icon, Input, Select, DatePicker2 } from '@alifd/next';
import PropTypes from 'prop-types';
import { request } from '../../globalLib';

@ConfigProvider.config
class ForbiddenDialog extends React.Component {
    static displayName = 'ForbiddenDialog';
    static propTypes = {
        queryRuleList: PropTypes.func,
        locale: PropTypes.object,
    };

    constructor(props) {
        super(props);
        this.state = {
            dialogVisible: false,
            info: {},
            errors: {},
        };
    }

    showError = (res) => {
        const { errors } = this.state;
        this.setState({
            errors: Object.assign(errors, res, {})
        });
    }

    show(_info) {
        let info = _info;
        this.setState({ info, dialogVisible: true });

    }

    hide = () => {
        this.setState({ dialogVisible: false, errors: {} });
    }

    onConfirm = () => {
        const { info = {} } = this.state;
        request({
            url: 'ops/rule/addRule',
            method: 'POST',
            data: info,
            dataType: 'json',
            success: (res) => {
                if (!res.success) {
                    this.showError(res);
                    return;
                }

                this.props.queryRuleList();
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

    fieldValueChange = (e) => {
        const { info = {} } = this.state;
        this.setState({
            info: Object.assign({}, info, e),
        });
    }

    getFormItemLayout = () => ({
        labelCol: { span: 6 },
        wrapperCol: { span: 14 },
    });

    onChange = (date, dateStr) => {
        const { info = {} } = this.state;
        if (dateStr.length > 1) {
            info.fromDate = dateStr[0];
            info.endDate = dateStr[1];
        } else {
            info.fromDate = '';
            info.endDate = '';
        }
        this.setState({
            info,
        });
    }

    render() {
        const formItemLayout = this.getFormItemLayout();
        const { RangePicker } = DatePicker2;
        const { dialogVisible, info, errors } = this.state;
        const { locale = {} } = this.props;
        const {
            forbiddenRule,
            ruleNameLabel,
            dateChooseLabel,
        } = locale;

        const helpTip = (
            <span>
            <Icon
              type="help"
              size="large"
              style={{ color: '#1DC11D', marginRight: 10, verticalAlign: 'middle' }}
            />
                {forbiddenRule}
            </span>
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
                      label={`${ruleNameLabel}:`}
                    >
                        <Input value={info.ruleName} onChange={ruleName => this.fieldValueChange({ ruleName })} />
                    </Form.Item>
                    <Form.Item
                      {...formItemLayout}
                      required
                      label={`${dateChooseLabel}:`}
                    >
                        <RangePicker onChange={this.onChange} />
                    </Form.Item>
                </Form>
            </Dialog>
        );
    }
}

export default ForbiddenDialog;