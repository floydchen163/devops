import React from 'react';
import {
    ConfigProvider,
    Dialog,
    Form,
    Icon,
    Input,
    Checkbox,
} from '@alifd/next';
import PropTypes from 'prop-types';
import { request } from '../../globalLib';

@ConfigProvider.config
class ConfigDialog extends React.Component {
    static displayName = 'ConfigDialog';
    static propTypes = {
        locale: PropTypes.object,
        callback: PropTypes.func,
    }

    constructor(props) {
        super(props);

        this.state = {
            dialogVisible: false,
            loading: true,
            config: {},
            errors: {},
        };
    }

    showError = (res) => {
        const { errors } = this.state;
        this.setState({
            errors: Object.assign(errors, res, {})
        });
    }

    createCodeMirror = (mode, value) => {
        const codePreview = this.refs.codePreview;
        if (codePreview) {
            codePreview.innerHTML = '';
            this.cm = window.CodeMirror(codePreview, {
                value,
                mode,
                height: 600,
                width: 500,
                lineNumbers: true,
                theme: 'mbo',
                lint: true,
                tabMode: 'indent',
                autoMatchParens: true,
                textWrapping: true,
                autofocus: true,
                gutters: ['CodeMirror-lint-markers'],
            });

            const changeDelay = (e) => {
                const { config = {} } = this.state;
                let content = e.getValue();
                config.content = content;
                this.setState({
                    config
                });
            };

            this.cm.on('change', changeDelay);
        }
    }

    show = (_config = {}) => {
        let config = _config;
        setTimeout(() => {
            this.createCodeMirror('text/plain', config.content);
        }, 50);
        this.setState({
            config,
            dialogVisible: true,
            errors: {},
        });
    }

    hide = () => {
        this.setState({ dialogVisible: false });
    }

    fieldValueChange(e) {
        const { config = {} } = this.state;
        this.setState({
            config: Object.assign({}, config, e),
        });
    }

    onConfirm = () => {
        const { config = {} } = this.state;
        request({
            method: 'POST',
            url: 'ops/config/add',
            dataType: 'json',
            data: config,
            success: (res) => {
                if (!res.success) {
                    this.showError(res);
                    return;
                }

                this.hide();
                if (this.props.callback) {
                    this.props.callback();
                }
            },
            error: res => {
                this.showError(res);
            },
        });
    }

    getFormItemLayout = () => ({
        labelCol: { span: 2 },
        wrapperCol: { span: 22 },
    });

    render() {
        const formItemLayout = this.getFormItemLayout();
        const { locale = {} } = this.props;
        const { dialogVisible, errors, config = {} } = this.state;
        const {
            configLabel,
            configContentLabel,
            configNameLabel,
            configDescLabel,
            configDescPlaceholder,
            configNamePlaceholder,
            configParseValsLabel,
            configParseVals,
        } = locale;

        const helpTip = (
            <span>
            <Icon
              type="help"
              size="large"
              style={{ color: '#1DC11D', marginRight: 10, verticalAlign: 'middle' }}
            />
                {configLabel}
            </span>
        );

        return (
            <Dialog
              className="service-detail-edit-dialog"
              style={{ width: 1200 }}
              title={helpTip}
              visible={dialogVisible}
              footerAlign="right"
              onOk={() => this.onConfirm()}
              onCancel={() => this.hide()}
              onClose={() => this.hide()}
            >
                <div style={{ textAlign: 'center' }} ><span style={{ color: 'red' }} >{ errors.msg }</span></div>
                <Form>
                    <Form.Item
                      {...formItemLayout}
                      required
                      label={`${configNameLabel}:`}
                    >
                        <Input value={config.configName} placeholder={configNamePlaceholder} onChange={configName => this.fieldValueChange({ configName })} />
                    </Form.Item>
                    <Form.Item
                      {...formItemLayout}
                      required
                      label={`${configDescLabel}:`}
                    >
                        <Input.TextArea
                          htmlType={'text'}
                          multiple
                          rows={3}
                          value={config.configDesc}
                          placeholder={configDescPlaceholder}
                          onChange={configDesc => this.fieldValueChange({ configDesc })}
                        />
                    </Form.Item>
                    <Form.Item
                      {...formItemLayout}
                      required
                      label={`${configContentLabel}:`}
                    >
                        <div ref={'codePreview'} />
                    </Form.Item>
                    <Form.Item
                      {...formItemLayout}
                      label={`${configParseValsLabel}:`}
                    >
                        <Checkbox defaultChecked checked={config.isParseVals} onChange={isParseVals => this.fieldValueChange({ isParseVals })} >{ configParseVals }</Checkbox>
                    </Form.Item>
                </Form>
            </Dialog>
        );
    }
}

export default ConfigDialog;