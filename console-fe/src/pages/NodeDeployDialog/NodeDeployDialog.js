import {
    ConfigProvider,
    Dialog,
    Form, Message,
    Select
} from '@alifd/next';
import React from 'react';
import PropTypes from 'prop-types';
import { request } from '../../globalLib';

@ConfigProvider.config
class NodeDeployDialog extends React.Component {

    static displayName = 'NodeDeployDialog';

    static propTypes = {
        locale: PropTypes.object,
    };

    constructor(props) {
        super(props);
        this.state = {
            dialogVisible: false,
            apps: [],
            imageVersions: [],
            deployInfo: {},
            hasSeq: false,
            errors: {},
        };
    }

    componentDidMount() {
        request({
            url: 'ops/app/userList',
            method: 'GET',
            success: (res) => {
                if (!res.success) {
                    this.showError(res);
                    this.setState({ apps: [] });
                    return;
                }

                let apps = res.data;
                this.setState({ apps });
            },
            error: (res) => {
                this.showError(res);
                this.setState({ apps: [] });
            }
        });
    }

    show(_deployInfo = {}) {
        let deployInfo = _deployInfo;
        this.setState({ deployInfo, dialogVisible: true, errors: {}, imageVersions: [], hasSeq: false });
    }

    getFormItemLayout = () => ({
        labelCol: { span: 6 },
        wrapperCol: { span: 14 },
    });

    fetchImageVersions = (version) => {
        let images = version.split(':');
        let a = images[0];
        let idx = a.indexOf('/');
        let appImagePath = a.substr(idx + 1);
        let params = [
            `appName=${appImagePath}`,
        ];
        request({
            url: `/ops/harbor/appInfo?${params.join('&')}`,
            method: 'GET',
            success: res => {
                if (!res.success) {
                    this.showError(res);
                    this.setState({ imageVersions: {} });
                    return;
                }

                this.setState({ imageVersions: res.data, errors: {} });
            },
            error: res => {
                this.showError(res);
                this.setState({ imageVersions: {} });
            },
        });
    }

    showError = (res) => {
        const { errors } = this.state;
        this.setState({
            errors: Object.assign(errors, res, {})
        });
    }

    hide = () => {
        this.setState({ dialogVisible: false });
    }

    fieldValueChange = (e) => {
        const { deployInfo = {} } = this.state;
        this.setState({
            deployInfo: Object.assign({}, deployInfo, e),
        });
    }

    appNameChoose = (e) => {
        const { deployInfo = {}, apps } = this.state;
        let imagePath = '';
        let id = 0;
        if (apps.length > 0) {
            for (let i = 0; i < apps.length; i++) {
                if (apps[i].appName == e.appName) {
                    imagePath = apps[i].imagePath;
                    id = apps[i].id;
                    break;
                }
            }
        }

        let a = { appName: e.appName, imageVersion: '', appId: id };
        this.setState({
            deployInfo: Object.assign({}, deployInfo, a),
            imageVersions: [],
        });

        this.fetchSeqInfo(id);
        this.fetchImageVersions(imagePath);
    }

    fetchSeqInfo = (id) => {
        let params = [
          `appId=${id}`
        ];
        request({
            url: `ops/app/seq?${params.join('&')}`,
            method: 'GET',
            success: res => {
                if (!res.success) {
                    Message.error(res.msg);
                    this.setState({ hasSeq: false });
                    return;
                }

                let hasSeq = res.data;
                this.setState({ hasSeq });
            },
            error: res => {
                Message.error(res);
            }
        });
    }

    confirm = () => {
        const { deployInfo } = this.state;
        request({
            url: 'ops/container/create',
            method: 'POST',
            dataType: 'json',
            data: deployInfo,
            success: res => {
                if (!res.success) {
                    this.showError(res);
                    return;
                }

                this.hide();
                this.setState({ errors: {} });
            },
            error: res => {
                this.showError(res);
            }
        });
    }

    render() {
        const formItemLayout = this.getFormItemLayout();
        const { dialogVisible, apps, errors, imageVersions, deployInfo, hasSeq } = this.state;
        const { locale = {} } = this.props;
        const {
            helpTip,
            appLabel,
            appVersionLabel,
            appHasSeqLabel,
        } = locale;

        let appEles = [];
        if (apps !== undefined && apps.length > 0) {
            apps.forEach(item => {
                appEles.push(<Select.Option value={item.appName} key={item.id}>{item.appName}</Select.Option>);
            });
        }

        let versionArray = [];
        if (imageVersions.tags !== undefined) {
            let tags = imageVersions.tags;
            const name = imageVersions.name;

            if (tags && tags.length > 0) {
                tags.forEach(item => {
                    versionArray.push(
                        <Select.Option value={item.name} key={item.name}>{item.name + '  '}</Select.Option>
                    );
                });
            }
        }

        let shortImageVersion = '';
        if (deployInfo.imageVersion !== undefined) {
            let images = deployInfo.imageVersion.split(':');
            shortImageVersion = images[0];
            if (images.length > 1) {
                shortImageVersion = images[1];
            }
        }

        return (
            <Dialog
              className="service-detail-edit-dialog"
              style={{ width: 600 }}
              title={helpTip}
              visible={dialogVisible}
              footerAlign="center"
              onCancel={() => this.hide()}
              onClose={() => this.hide()}
              onOk={() => this.confirm()}
            >
                <div style={{ textAlign: 'center' }} ><span style={{ color: 'red' }} >{ errors.msg }</span></div>
                <Form>
                    <Form.Item
                      {...formItemLayout}
                      required
                      label={`${appLabel}:`}
                    >
                        <Select value={deployInfo.appName} style={{ width: 200 }} showSearch onChange={appName => this.appNameChoose({ appName })} >
                            {appEles}
                        </Select>
                    </Form.Item>
                    <Form.Item
                      {...formItemLayout}
                      label={`${appVersionLabel}:`}
                      required
                    >
                        <Select value={shortImageVersion} style={{ width: 200 }} onChange={imageVersion => this.fieldValueChange({ imageVersion })} >
                            {versionArray}
                        </Select>
                    </Form.Item>

                    {hasSeq &&
                        <Form.Item
                          {...formItemLayout}
                          label={`${appHasSeqLabel}:`}
                          required
                        >
                            <Select value={deployInfo.seq} style={{ width: 200 }} onChange={seq => this.fieldValueChange({ seq })} >
                                <Select.Option value={0}>0</Select.Option>
                                <Select.Option value={1}>1</Select.Option>
                                <Select.Option value={2}>2</Select.Option>
                                <Select.Option value={3}>3</Select.Option>
                                <Select.Option value={4}>4</Select.Option>
                                <Select.Option value={5}>5</Select.Option>
                                <Select.Option value={6}>6</Select.Option>
                                <Select.Option value={7}>7</Select.Option>
                                <Select.Option value={8}>8</Select.Option>
                                <Select.Option value={9}>9</Select.Option>
                            </Select>
                        </Form.Item>
                    }
                </Form>
            </Dialog>
        );
    }

}

export default NodeDeployDialog;