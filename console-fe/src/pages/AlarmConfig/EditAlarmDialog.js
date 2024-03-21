import React from 'react';
import {
    ConfigProvider,
    Dialog,
    Form,
    Icon,
    Input,
    Switch,
} from '@alifd/next';

import PropTypes from 'prop-types';

import { request } from '../../globalLib';

@ConfigProvider.config
class EditAlarmDialog extends React.Component {
    static displayName = 'EditAlarmDialog';

    static propTypes = {
        queryServiceList: PropTypes.func,
        locale: PropTypes.object,
    };

    constructor(props) {
        super(props);
        this.state = {
            isCreate: false,
            alarmConfig: {},
            editAlarmDialogVisible: false,
            errors: {},
        };
        this.show = this.show.bind(this);
    }

    show(_editAlarm = {}) {
        let alarmConfig = _editAlarm;
        const { id } = _editAlarm;
        this.setState({ editAlarmDialogVisible: true, alarmConfig, isCreate: !id });
    }

    hide() {
        this.setState({ editAlarmDialogVisible: false });
    }

    onConfirm() {
        const alarmConfig = Object.assign({}, this.state.alarmConfig);
        const { appName, alarmToken = '', receivers = '', restart } = alarmConfig;
        request({
            method: 'POST',
            url: 'ops/health/configAlarm',
            dataType: 'json',
            data: {
                alarmToken,
                appName,
                receivers,
                restart,
            },
            beforeSend: () => this.setState({ loading: true }),
            success: res => {
                if (!res.success) {
                    this.showError(res);
                    return;
                }

                this.hide();
                this.props.queryServiceList();
            },
            error: res => {
                this.showError(res);
            },
            complete: () => {
                this.setState({ loading: false });
            },
        });
    }

    showError = (res) => {
        const { errors } = this.state;
        this.setState({
            errors: Object.assign(errors, res, {})
        });
    }

    onChangeValue(changeVal) {
        const { alarmConfig = {} } = this.state;
        this.setState({
            alarmConfig: Object.assign({}, alarmConfig, changeVal),
        });
    }

    getFormItemLayout = () => ({
        labelCol: { span: 6 },
        wrapperCol: { span: 14 },
    });

    render() {
        const formItemLayout = this.getFormItemLayout();
        const { locale = {} } = this.props;
        const { isCreate, editAlarmDialogVisible, alarmConfig, errors } = this.state;
        let disabled = true;
        const helpTip = (
            <span>
            <Icon
              type="help"
              size="large"
              style={{ color: '#1DC11D', marginRight: 10, verticalAlign: 'middle' }}
            />
                {isCreate ? locale.createAlarmConfig : locale.updateAlarmConfig}
            </span>
        );

        return (
            <Dialog
              className="service-detail-edit-dialog"
              style={{ width: 600 }}
              title={helpTip}
              visible={editAlarmDialogVisible}
              onOk={() => this.onConfirm()}
              onCancel={() => this.hide()}
              onClose={() => this.hide()}
            >
                <div style={{ textAlign: 'center' }} ><span style={{ color: 'red' }} >{ errors.msg }</span></div>
                <Form>
                    <Form.Item
                      {...formItemLayout}
                      label={`${locale.serviceNameLabel}:`}
                    >
                        <Input value={alarmConfig.appName} disabled={disabled} />
                    </Form.Item>
                    <Form.Item
                      {...formItemLayout}
                      label={`${locale.dingtalkToken}:`}
                      {...errors.alarmUrl}
                    >
                        <Input value={alarmConfig.alarmToken ? alarmConfig.alarmToken : ''} onChange={alarmToken => this.onChangeValue({ alarmToken })} />
                    </Form.Item>
                    <Form.Item
                      {...formItemLayout}
                      label={`${locale.receivers}:`}
                    >
                        <Input value={alarmConfig.receivers ? alarmConfig.receivers : ''} onChange={receivers => this.onChangeValue({ receivers })} placeholder={`${locale.receiversPlaceholder}`} />
                    </Form.Item>
                    <Form.Item
                      {...formItemLayout}
                      label={`${locale.restartLabel}:`}
                    >
                        <Switch autoWidth size={'small'} defaultChecked={alarmConfig.restart ? alarmConfig.restart : false} onChange={restart => this.onChangeValue({ restart })} />
                    </Form.Item>
                </Form>
            </Dialog>
        );
    }
}

export default EditAlarmDialog;
