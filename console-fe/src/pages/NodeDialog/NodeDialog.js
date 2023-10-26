import React from 'react';
import { ConfigProvider, Dialog, Form, Icon, Input, Select } from '@alifd/next';
import PropTypes from 'prop-types';
import { request } from '../../globalLib';

@ConfigProvider.config
class NodeDialog extends React.Component {
    static displayName = 'NodeDialog';
    static propTypes = {
        queryNodeList: PropTypes.func,
        locale: PropTypes.object,
    };

    constructor(props) {
        super(props);
        this.state = {
            dialogVisible: false,
            nodeInfo: {},
            errors: {},
        };
    }

    show(_nodeInfo = {}) {
        let nodeInfo = _nodeInfo;
        let errors = {};
        let detail = '';
        this.setState({ dialogVisible: true, nodeInfo, errors, detail });
    }

    hide() {
        this.setState({ dialogVisible: false });
        this.props.queryNodeList();
    }

    getFormItemLayout = () => ({
        labelCol: { span: 6 },
        wrapperCol: { span: 14 },
    });

    fieldValueChange = (e) => {
        const { nodeInfo = {} } = this.state;
        this.setState({
            nodeInfo: Object.assign({}, nodeInfo, e),
        });
    }

    showError = (res) => {
        const { errors } = this.state;
        this.setState({
            errors: Object.assign(errors, res, {})
        });
    }

    onConfirm = () => {
        const { nodeInfo } = this.state;
        let url = 'ops/node/add';
        request({
            method: 'POST',
            url,
            data: nodeInfo,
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
        const { dialogVisible, nodeInfo, errors } = this.state;
        const { locale = {} } = this.props;
        const {
            createNode,
            urlNameLabel,
            urlNamePlaceholder,
        } = locale;

        const helpTip = (
            <span>
            <Icon
              type="help"
              size="large"
              style={{ color: '#1DC11D', marginRight: 10, verticalAlign: 'middle' }}
            />
                {createNode}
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
                      label={`${urlNameLabel}:`}
                    >
                        <Input value={nodeInfo.url} placeholder={urlNamePlaceholder} onChange={url => this.fieldValueChange({ url })} />
                    </Form.Item>
                </Form>
            </Dialog>
        );
    }
}

export default NodeDialog;