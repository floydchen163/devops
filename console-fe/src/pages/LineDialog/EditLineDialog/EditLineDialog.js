import React from 'react';
import { ConfigProvider, Dialog, Form, Icon, Input, Select } from '@alifd/next';
import PropTypes from 'prop-types';
import { request } from '../../../globalLib';

@ConfigProvider.config
class EditLineDialog extends React.Component {
    static displayName = 'EditLineDialog';
    static propTypes = {
        queryLineList: PropTypes.func,
        locale: PropTypes.object,
    };

    constructor(props) {
        super(props);
        this.state = {
            isCreate: false,
            dialogVisible: false,
            line: {},
            errors: {},
        };
    }

    show(_line = {}) {
        let line = _line;
        let isCreate = (line.id === undefined || line.id == null);
        let errors = {};
        let detail = '';
        this.setState({ dialogVisible: true, line, isCreate, errors, detail });
    }

    hide() {
        this.setState({ dialogVisible: false });
        this.props.queryLineList();
    }

    getFormItemLayout = () => ({
        labelCol: { span: 6 },
        wrapperCol: { span: 14 },
    });

    fieldValueChange = (e) => {
        const { line = {} } = this.state;
        this.setState({
            line: Object.assign({}, line, e),
        });
    }

    showError = (res) => {
        const { errors } = this.state;
        this.setState({
            errors: Object.assign(errors, res, {})
        });
    }

    onConfirm = () => {
        const { isCreate, line } = this.state;
        let url = '';
        if (isCreate) {
            url = 'ops/line/add';
        } else {
            url = 'ops/line/modify';
        }
        request({
            method: 'POST',
            url,
            data: line,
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
        const { isCreate, dialogVisible, line, errors } = this.state;
        const { locale = {} } = this.props;
        const {
            createLine,
            modifyLine,
            lineNameLabel,
            lineNamePlaceholder,
        } = locale;

        const helpTip = (
            <span>
            <Icon
              type="help"
              size="large"
              style={{ color: '#1DC11D', marginRight: 10, verticalAlign: 'middle' }}
            />
                {isCreate ? createLine : modifyLine}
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
                      label={`${lineNameLabel}:`}
                    >
                        <Input value={line.serviceLineName} placeholder={lineNamePlaceholder} onChange={serviceLineName => this.fieldValueChange({ serviceLineName })} />
                    </Form.Item>
                </Form>
            </Dialog>
        );
    }
}

export default EditLineDialog;