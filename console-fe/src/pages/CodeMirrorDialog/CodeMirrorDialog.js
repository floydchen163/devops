import React from 'react';
import {
    Button,
    ConfigProvider,
    Dialog,
    Form,
    Icon,
    Loading,
    Checkbox
} from '@alifd/next';
import PropTypes from 'prop-types';
import { request } from '../../globalLib';

@ConfigProvider.config
class CodeMirrorDialog extends React.Component {

    static displayName = 'CodeMirrorDialog';

    static propTypes = {
        locale: PropTypes.object,
        confirm: PropTypes.func,
    };

    constructor(props) {
        super(props);

        this.state = {
            dialogVisible: false,
            loading: true,
            info: {},
            app: {},
            errors: {},
        };
    }

    show = (_app = {}) => {
        let app = _app;
        this.setState({
            app,
            dialogVisible: true,
            errors: {},
        });

        setTimeout(() => {
            this.getData();
        }, 50);
    }

    getData() {
        const { app, info } = this.state;
        let url = app.url;
        let mode = app.mode;
        request({
            method: 'GET',
            url,
            success: (res) => {
                if (!res.success) {
                    this.showError(res);
                    this.setState({ loading: false, info: {} });
                    return;
                }

                let data = res.data;
                info.content = data.content;
                info.isParseVals = data.isParseVals;
                this.createCodeMirror(mode, info.content);
                this.setState({ loading: false, info });
            },

            error: res => {
                this.showError(res);
                this.setState({ loading: false, info: {} });
            },
        });
    }

    createCodeMirror(mode, value) {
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
                const { info = {} } = this.state;
                let content = e.getValue();
                info.content = content;
                this.setState({
                    info
                });
            };

            this.cm.on('change', changeDelay);
        }
    }

    hide = () => {
        this.setState({ dialogVisible: false });
    }

    showError = (res) => {
        const { errors } = this.state;
        this.setState({
            errors: Object.assign(errors, res, {})
        });
    }

    getFormItemLayout = () => ({
        labelCol: { span: 0 },
        wrapperCol: { span: 24 },
    });

    fieldValueChange(e) {
        const { info = {} } = this.state;
        this.setState({
            info: Object.assign({}, info, e),
        });
    }

    onConfirm = () => {
        const { confirm } = this.props;
        const { info, app } = this.state;
        info.id = app.id;
        request({
            method: 'POST',
            url: app.editUrl,
            dataType: 'json',
            data: info,
            success: (res) => {
                if (res.success) {
                    this.hide();
                    if (confirm !== undefined) {
                        confirm();
                    }
                } else {
                    this.showError(res);
                }
            },
            error: res => {
                this.showError(res);
            },
        });
    }

    render() {
        const formItemLayout = this.getFormItemLayout();
        const { locale = {}, confirm } = this.props;
        const { dialogVisible, errors, app, info } = this.state;
        const {
            codeMirrorLabel,
            configParseVals,
        } = locale;

        let showInfo = codeMirrorLabel;
        if (app.showInfo !== undefined) {
            showInfo = showInfo + '-' + app.showInfo;
        }

        const helpTip = (
            <span>
            <Icon
              type="help"
              size="large"
              style={{ color: '#1DC11D', marginRight: 10, verticalAlign: 'middle' }}
            />
                {showInfo}
            </span>
        );

        let buttons = [];
        if (app.editable !== undefined) {
            buttons.push(<Button key={'confirm'} className={'next-btn next-medium next-btn-primary next-dialog-btn'} onClick={() => this.onConfirm()}>编辑</Button>);
        }
        buttons.push(<Button key={'cancel'} className={'next-btn next-medium next-btn-normal  next-dialog-btn'} onClick={() => this.hide()}>取消</Button>);

        const footer = (
            <div className={'next-dialog-right'}>
                {buttons}
            </div>
        );

        return (
            <Dialog
              className="service-detail-edit-dialog"
              style={{ width: 1000 }}
              title={helpTip}
              visible={dialogVisible}
              footerAlign="right"
              footer={footer}
              onCancel={() => this.hide()}
              onClose={() => this.hide()}
            >
              <Loading style={{ position: 'relative', width: '100%', }} visible={this.state.loading} tip="Loading..." color="#333">
                <div style={{ textAlign: 'center' }} ><span style={{ color: 'red' }} >{ errors.msg }</span></div>
                <Form
                  {...formItemLayout}
                >
                    <Form.Item>
                        <div ref={'codePreview'} />
                    </Form.Item>
                    {info.isParseVals !== undefined && info.isParseVals != undefined &&
                    (<Form.Item><Checkbox defaultChecked checked={info.isParseVals} onChange={isParseVals => this.fieldValueChange({ isParseVals })}>{ configParseVals }</Checkbox></Form.Item>)
                    }
                </Form>
              </Loading>
            </Dialog>
        );
    }
}

export default CodeMirrorDialog;