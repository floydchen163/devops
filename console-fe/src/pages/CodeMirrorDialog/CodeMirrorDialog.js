import React from 'react';
import {
    Button,
    ConfigProvider,
    Dialog,
    Form,
    Icon,
    Loading
} from '@alifd/next';
import PropTypes from 'prop-types';
import { request } from '../../globalLib';

@ConfigProvider.config
class CodeMirrorDialog extends React.Component {

    static displayName = 'CodeMirrorDialog';

    static propTypes = {
        locale: PropTypes.object,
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

                let content = res.data;
                info.content = content;
                this.createCodeMirror(mode, content);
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

    render() {
        const formItemLayout = this.getFormItemLayout();
        const { locale = {} } = this.props;
        const { dialogVisible, errors } = this.state;
        const {
            codeMirrorLabel,
        } = locale;

        const helpTip = (
            <span>
            <Icon
              type="help"
              size="large"
              style={{ color: '#1DC11D', marginRight: 10, verticalAlign: 'middle' }}
            />
                {codeMirrorLabel}
            </span>
        );

        const footer = (
            <div className={'next-dialog-right'}>
                <Button className={'next-btn next-medium next-btn-normal  next-dialog-btn'} onClick={() => this.hide()}>取消</Button>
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
                </Form>
              </Loading>
            </Dialog>
        );
    }
}

export default CodeMirrorDialog;