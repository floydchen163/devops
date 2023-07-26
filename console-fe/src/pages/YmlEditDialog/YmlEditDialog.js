import React from 'react';
import { ConfigProvider, Dialog, Form, Icon, Loading } from '@alifd/next';
import PropTypes from 'prop-types';
import { request } from '../../globalLib';

@ConfigProvider.config
class YmlEditDialog extends React.Component {

    static displayName = 'YmlEditDialog';

    static propTypes = {
        locale: PropTypes.object,
    };

    constructor(props) {
        super(props);

        this.state = {
            dialogVisible: false,
            loading: true,
            ymlInfo: {},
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
        const { app, ymlInfo } = this.state;
        let appName = app.appName;
        let resources = app.resources;
        const params = [
            `appName=${appName}`,
            `resources=${resources}`
        ];
        request({
            method: 'GET',
            url: `ops/deploy/yml?${params.join('&')}`,
            success: (res) => {
                if (!res.success) {
                    this.showError(res);
                    this.setState({ loading: false, ymlInfo: {} });
                    return;
                }

                let content = res.data;
                ymlInfo.content = content;
                this.createCodeMirror('text/yaml', content);
                this.setState({ loading: false, ymlInfo });
            },

            error: res => {
                this.showError(res);
                this.setState({ loading: false, ymlInfo: {} });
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
                const { ymlInfo = {} } = this.state;
                let content = e.getValue();
                ymlInfo.content = content;
                this.setState({
                    ymlInfo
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

    onConfirm = () => {
        const { ymlInfo, app } = this.state;
        console.info(JSON.stringify(ymlInfo));
        let data = {};
        data.ymlContent = ymlInfo.content;
        data.appName = app.appName;
        request({
            method: 'POST',
            url: 'ops/yml/deploy',
            data,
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
        });
    };

    fieldValueChange(e) {
        const { ymlInfo = {} } = this.state;
        this.setState({
            ymlInfo: Object.assign({}, ymlInfo, e),
        });
    }

    render() {
        const formItemLayout = this.getFormItemLayout();
        const { locale = {} } = this.props;
        const { dialogVisible, errors } = this.state;
        const {
            ymlEditLabel,
        } = locale;

        const helpTip = (
            <span>
            <Icon
              type="help"
              size="large"
              style={{ color: '#1DC11D', marginRight: 10, verticalAlign: 'middle' }}
            />
                {ymlEditLabel}
            </span>
        );

        return (
            <Dialog
              className="service-detail-edit-dialog"
              style={{ width: 1000 }}
              title={helpTip}
              visible={dialogVisible}
              footerAlign="right"
              onOk={() => this.onConfirm()}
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

export default YmlEditDialog;