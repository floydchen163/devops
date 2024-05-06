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
        serviceLines: PropTypes.array,
    };

    constructor(props) {
        super(props);
        this.state = {
            isCreate: false,
            dialogVisible: false,
            nodeInfo: {},
            errors: {},
        };
    }

    show(_nodeInfo = {}) {
        let nodeInfo = _nodeInfo;
        let errors = {};
        let detail = '';
        let isCreate = (nodeInfo.id === undefined || nodeInfo.id == null);
        this.setState({ dialogVisible: true, nodeInfo, isCreate, errors, detail });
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
        const { nodeInfo, isCreate } = this.state;
        let url = '';
        if (isCreate) {
            url = 'ops/node/add';
        } else {
            url = 'ops/node/modify';
        }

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
        const { dialogVisible, nodeInfo, errors, isCreate } = this.state;
        const { locale = {}, serviceLines = [] } = this.props;
        const {
            createNode,
            urlNameLabel,
            urlNamePlaceholder,
            serviceLineLabel,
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

        let selectList = [];
        serviceLines.forEach(item => {
            selectList.push(<Select.Option value={item.id} key={item.id}>{item.serviceLineName}</Select.Option>);
        });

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
                        <Input value={nodeInfo.url} placeholder={urlNamePlaceholder} onChange={url => this.fieldValueChange({ url })} disabled={!isCreate} />
                    </Form.Item>
                </Form>
                <Form>
                    <Form.Item
                      {...formItemLayout}
                      required
                      label={`${serviceLineLabel}:`}
                    >
                        <Select style={{ width: 300 }} value={nodeInfo.serviceLineIds} onChange={serviceLineIds => this.fieldValueChange({ serviceLineIds })} mode={'multiple'}>
                            {selectList}
                        </Select>
                    </Form.Item>
                </Form>
            </Dialog>
        );
    }
}

export default NodeDialog;