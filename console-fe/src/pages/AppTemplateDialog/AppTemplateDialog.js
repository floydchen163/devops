import React from 'react';
import PropTypes from 'prop-types';
import { request } from '../../globalLib';
import {
    ConfigProvider,
    Message,
    Dialog,
    Icon,
    Input,
    Form,
    Select,
    Button,
    Switch,
    NumberPicker,
    Table, Checkbox,
} from '@alifd/next';
const { Column } = Table;

const defaultInterval = 300;
const defaultStartPeriod = 180;
const defaultTimeout = 30;
const defaultRetries = 2;

@ConfigProvider.config
class AppTemplateDialog extends React.Component {

    static displayName = 'AppTemplateDialog';
    static propTypes = {
        locale: PropTypes.object,
    };

    constructor(props) {
        super(props);
        this.state = {
            loading: false,
            dialogVisible: false,
            id: 0,
            template: {},
            imagePaths: [],
            errors: {},
            fileErrors: {},
            fileInfo: {},
            envs: [],
        };
    }

    componentDidMount() {
        request({
            url: 'ops/app/imagePaths',
            method: 'GET',
            success: (res) => {
                if (!res.success) {
                    this.showError(res);
                    this.setState({ imagePaths: [] });
                    return;
                }

                let imagePaths = res.data;
                this.setState({ imagePaths });
            },
            error: (res) => {
                this.showError(res);
                this.setState({ imagePaths: [] });
            }
        });
    }

    publicPortChange(k, e) {
        const { template } = this.state;
        let ports = (template.ports === undefined) ? [] : template.ports;
        let idx = e.target.parentElement.getAttribute('data-item');
        let l = parseInt(idx);
        if (l >= ports.length) {
            ports.push({ publicPort: k.trim() });
        } else {
            let obj = ports[l];
            obj.publicPort = k.trim();
            ports[l] = obj;
        }

        template.ports = ports;
        this.setState({ template });
    }

    privatePortChange(v, e) {
        const { template } = this.state;
        let ports = (template.ports === undefined) ? [] : template.ports;
        let idx = e.target.parentElement.getAttribute('data-item');
        let l = parseInt(idx);
        if (l >= ports.length) {
            ports.push({ privatePort: v.trim() });
        } else {
            let obj = ports[l];
            obj.privatePort = v.trim();
            ports[l] = obj;
        }

        template.ports = ports;
        this.setState({ template });
    }

    portDelete(e) {
        const { template } = this.state;
        let ports = (template.ports === undefined) ? [] : template.ports;
        let idx = e.target.getAttribute('data-item');
        if (idx === undefined || idx == null) {
            idx = e.target.parentElement.getAttribute('data-item');
        }
        let l = parseInt(idx);
        if (l < ports.length) {
            ports.splice(l, 1);
        }

        template.ports = ports;
        this.setState({ template });
    }

    envKeyChange = (v, e) => {
        const { envs } = this.state;
        let idx = e.target.parentElement.getAttribute('data-item');
        let l = parseInt(idx);
        if (l >= envs.length) {
            envs.push({ name: v.trim() });
        } else {
            let obj = envs[l];
            obj.name = v.trim();
            envs[l] = obj;
        }

        this.setState({ envs });
    };

    envValueChange = (v, e) => {
        const { envs } = this.state;
        let idx = e.target.parentElement.getAttribute('data-item');
        let l = parseInt(idx);
        if (l >= envs.length) {
            envs.push({ value: v });
        } else {
            let obj = envs[l];
            obj.value = v;
            envs[l] = obj;
        }

        this.setState({ envs });
    };

    envDelete = (e) => {
        const { envs } = this.state;
        let idx = e.target.getAttribute('data-item');
        if (idx === undefined || idx == null) {
            idx = e.target.parentElement.getAttribute('data-item');
        }
        let l = parseInt(idx);
        if (l < envs.length) {
            envs.splice(l, 1);
        }

        this.setState({ envs });
    }

    mountKeyChange(k, e) {
        const { template } = this.state;
        let mounts = (template.mounts === undefined) ? [] : template.mounts;
        let idx = e.target.parentElement.getAttribute('data-item');
        let l = parseInt(idx);
        if (l >= mounts.length) {
            mounts.push({ source: k.trim() });
        } else {
            let obj = mounts[l];
            obj.source = k.trim();
            mounts[l] = obj;
        }

        template.mounts = mounts;
        this.setState({ template });
    }

    mountValueChange(v, e) {
        const { template } = this.state;
        let mounts = (template.mounts === undefined) ? [] : template.mounts;
        let idx = e.target.parentElement.getAttribute('data-item');
        let l = parseInt(idx);
        if (l >= mounts.length) {
            mounts.push({ destination: v.trim() });
        } else {
            let obj = mounts[l];
            obj.destination = v.trim();
            mounts[l] = obj;
        }

        template.mounts = mounts;
        this.setState({ template });
    }

    mountDelete(e) {
        const { template } = this.state;
        let mounts = (template.mounts === undefined) ? [] : template.mounts;
        let idx = e.target.getAttribute('data-item');
        if (idx === undefined || idx == null) {
            idx = e.target.parentElement.getAttribute('data-item');
        }
        let l = parseInt(idx);
        if (l < mounts.length) {
            mounts.splice(l, 1);
        }

        template.mounts = mounts;
        this.setState({ template });
    }

    queryTemplateInfo = () => {
        const { id } = this.state;
        let params = [
            `id=${id}`
        ];
        request({
            url: `ops/app-template/get?${params.join('&')}`,
            method: 'GET',
            success: res => {
                if (!res.success) {
                    Message.error(res.msg);
                    this.hide();
                    return;
                }
                let template = res.data;
                let envMap = (template.envs === undefined) ? {} : template.envs;
                let envs = [];
                Object.keys(envMap).forEach(k => {
                    envs.push({ name: k, value: envMap[k] });
                });

                this.setState({
                    dialogVisible: true,
                    template,
                    envs,
                    errors: {},
                    fileErrors: {},
                    fileInfo: {},
                });
            },
            error: res => {
                Message.error(res);
                this.setState({ logs: '', errors: {} });
            }
        });
    }

    show(_id = {}) {
        let id = _id;
        this.setState({ id });
        setTimeout(this.queryTemplateInfo, 50);
    }

    getFormItemLayout = () => ({
        labelCol: { span: 6 },
        wrapperCol: { span: 14 },
    });

    getFullFormItemLayout = () => ({
        labelCol: { span: 4 },
        wrapperCol: { span: 16 },
    });

    hide = () => {
        this.setState({
            dialogVisible: false,
        });
    }

    fieldValueChange = (e) => {
        const { template = {} } = this.state;
        this.setState({
            template: Object.assign({}, template, e),
        });
    }

    fileFieldValueChange = (e) => {
        const { fileInfo = {} } = this.state;
        this.setState({
            fileInfo: Object.assign({}, fileInfo, e),
        });
    }

    healthConfigFieldChange = (e) => {
        const { template = {} } = this.state;
        let healthConfig = template.healthConfig;
        let newHealthConfig = Object.assign({}, healthConfig, e);
        template.healthConfig = newHealthConfig;
        this.setState({ template });
    }

    cmdEnabledChange = (checked) => {
        const { template = {} } = this.state;
        let c = template.cmdEnabled;
        template.cmdEnabled = checked;
        if (checked && c === undefined) {
            template.cmdText = '';
            template.cmdArgs = '';
        }
        this.setState({ template });
    }

    healthConfigChange = (checked) => {
        const { template = {} } = this.state;
        let healthConfig = template.healthConfig;
        template.healthEnable = checked;
        if (checked && healthConfig === undefined) {
            healthConfig = {
                test: '',
                interval: defaultInterval,
                startPeriod: defaultStartPeriod,
                timeout: defaultTimeout,
                retries: defaultRetries,
            };
            template.healthConfig = healthConfig;
        }
        this.setState({ template });
    }

    showError = (res) => {
        const { errors } = this.state;
        this.setState({
            errors: Object.assign(errors, res, {})
        });
    }

    showFileError = (res) => {
        const { fileErrors } = this.state;
        this.setState({
            fileErrors: Object.assign(fileErrors, res, {})
        });
    }

    confirm = () => {
        const { template, envs } = this.state;
        let envMap = {};
        envs.forEach(e => {
            Object.assign(envMap, { [e.name]: e.value });
        });

        template.envs = envMap;
        request({
            url: 'ops/app-template/edit',
            method: 'POST',
            data: template,
            dataType: 'json',
            success: res => {
                if (!res.success) {
                    this.showError(res);
                    return;
                }
                this.hide();
            },
            error: (res) => {
                this.showError(res);
            },
        });
    }

    addFile = () => {
        const { id, fileInfo = {}, template } = this.state;
        let f = {};
        f.appId = id;
        f.configId = fileInfo.configId;
        f.mapperFilePath = fileInfo.mapperFilePath;
        request({
            url: 'ops/app-file/add',
            method: 'POST',
            dataType: 'json',
            data: f,
            success: res => {
                if (!res.success) {
                    this.showFileError(res);
                    return;
                }

                template.appFileConfigList = res.data;
                this.setState({
                    template,
                    fileErrors: {},
                    fileInfo: {},
                });
            },
            error: res => {
                this.showFileError(res);
            }
        });
    }

    deleteFileRecord = (record) => {
        const { template } = this.state;
        request({
            url: `ops/app-file/delete?id=${record.id}`,
            method: 'GET',
            success: res => {
                if (!res.success) {
                    this.showFileError(res);
                    return;
                }

                template.appFileConfigList = res.data;
                this.setState({
                    template,
                    fileErrors: {},
                });
            },
            error: res => {
                this.showFileError(res);
            }
        });
    }

    render() {
        const formItemLayout = this.getFormItemLayout();
        const fullFormItemLayout = this.getFullFormItemLayout();
        const { dialogVisible, errors, template, imagePaths, envs, fileErrors, fileInfo } = this.state;
        const { locale = {} } = this.props;
        const {
            appTemplateSetting,
            appNameLabel,
            imagePathLabel,
            networkModeLabel,
            restartLabel,
            privilegedLabel,
            containerUserLabel,
            containerUserPlaceholder,
            stopTimeoutLabel,
            portsSettingLabel,
            portPublicLabel,
            portPrivateLabel,
            envSettingLabel,
            sourceFileLabel,
            targetFileLabel,
            mountSettingLabel,
            healthConfigLabel,
            healthConfigSettingLabel,
            checkCommandLabel,
            checkIntervalLabel,
            checkRetriesLabel,
            checkStartPeriodLabel,
            checkTimeoutLabel,
            healthCheckAddressLabel,
            healthCheckPathLabel,
            healthCheckAddressPlaceholder,
            healthCheckPathPlaceholder,
            healthCheckTypeLabel,
            resourceCpusLabel,
            resourceMemoryLabel,
            fileSettingLabel,
            pubNoData,
            columnFilePathLabel,
            columnConfigNameLabel,
            commandTextLabel,
            commandArgsLabel,
            cmdEnabledLabel,
            operation,
            deleteLabel,
            addFileLabel,
        } = locale;

        // 镜像路径
        let pathEles = [];
        if (imagePaths !== undefined && imagePaths.length > 0) {
            imagePaths.forEach(item => {
                pathEles.push(<Select.Option value={item.name} key={item.id}>{item.name}</Select.Option>);
            });
        }

        let cmdInfoEles = [];
        if (template.cmdEnabled) {
            let cmdText = (template.cmdText === undefined) ? '' : template.cmdText;
            let cmdArgs = (template.cmdArgs === undefined) ? '' : template.cmdArgs;
            cmdInfoEles.push(
                <Form.Item label={commandTextLabel} {...formItemLayout} key={template.id + '-cmdText'}>
                    <Input value={cmdText} onChange={cmdText => this.fieldValueChange({ cmdText })} />
                </Form.Item>
            );
            cmdInfoEles.push(
                <Form.Item label={commandArgsLabel} {...formItemLayout} key={template.id + '-cmdArgs'}>
                    <Input.TextArea
                      htmlType={'text'}
                      multiple
                      rows={5}
                      value={cmdArgs}
                      onChange={cmdArgs => this.fieldValueChange({ cmdArgs })}
                    />
                </Form.Item>
            );
        }

        // 端口映射
        let portsElement = [];
        let networkMode = template.networkMode;
        if (networkMode !== undefined && networkMode == 'default') {
            let portDetailList = [];
            let ports = (template.ports === undefined) ? [] : template.ports;
            for (let i = 0; i < ports.length; i++) {
                let obj = ports[i];
                portDetailList.push(
                    <div key={'port-' + i} style={{ marginBottom: '8px' }}>
                        <div style={{ display: 'inline' }}>
                            <span style={{ paddingRight: '6px' }}>{portPublicLabel}:</span><Input value={obj.publicPort} data-item={i} onChange={(k, e) => this.publicPortChange(k, e)} style={{ width: '150px' }} />
                            <span style={{ padding: '0 6px' }}>{portPrivateLabel}:</span><Input value={obj.privatePort} data-item={i} onChange={(v, e) => this.privatePortChange(v, e)} style={{ width: '150px' }} />
                            <Button onClick={(e) => this.portDelete(e)} data-item={i} style={{ marginLeft: '6px' }}>-</Button>
                        </div>
                    </div>
                );
            }

            let portDefaultIndex = ports.length;
            portDetailList.push((
                <div key={'port-' + portDefaultIndex}>
                    <div style={{ display: 'inline' }}>
                        <span style={{ paddingRight: '6px' }}>{portPublicLabel}:</span><Input value={''} data-item={portDefaultIndex} onChange={(k, e) => this.publicPortChange(k, e)} style={{ width: '150px' }} />
                        <span style={{ padding: '0 6px' }}>{portPrivateLabel}:</span><Input value={''} data-item={portDefaultIndex} onChange={(v, e) => this.privatePortChange(v, e)} style={{ width: '150px' }} />
                    </div>
                </div>
            ));

            portsElement.push(
                <Form.Item
                  key={template.id + '-port'}
                  {...formItemLayout}
                  label={`${portsSettingLabel}:`}
                >
                    <div>
                        {portDetailList}
                    </div>
                </Form.Item>
            );
        }

        // 系统变量
        let envElementList = [];
        for (let i = 0; i < envs.length; i++) {
            let obj = envs[i];
            envElementList.push(
                <div key={'env-' + i} style={{ marginBottom: '8px' }}>
                    <div style={{ display: 'inline' }}>
                        <span style={{ paddingRight: '6px' }}>key:</span><Input value={obj.name} data-item={i} onChange={(k, e) => this.envKeyChange(k, e)} style={{ width: '100px' }} />
                        <span style={{ padding: '0 6px' }}>value:</span><Input value={obj.value} data-item={i} onChange={(v, e) => this.envValueChange(v, e)} style={{ width: '300px' }} />
                        <Button onClick={(e) => this.envDelete(e)} data-item={i} style={{ marginLeft: '6px' }}>-</Button>
                    </div>
                </div>
            );
        }

        let envDefaultIndex = envs.length;
        envElementList.push((
            <div key={'env-' + envDefaultIndex}>
                <div style={{ display: 'inline' }}>
                    <span style={{ paddingRight: '6px' }}>key:</span><Input value={''} data-item={envDefaultIndex} onChange={(k, e) => this.envKeyChange(k, e)} style={{ width: '100px' }} />
                    <span style={{ padding: '0 6px' }}>value:</span><Input value={''} data-item={envDefaultIndex} onChange={(v, e) => this.envValueChange(v, e)} style={{ width: '300px' }} />
                </div>
            </div>
        ));

        // 系统挂载
        let mounts = (template.mounts === undefined) ? [] : template.mounts;
        let mountElementList = [];
        for (let i = 0; i < mounts.length; i++) {
            let obj = mounts[i];
            mountElementList.push(
                <div key={'mount-' + i} style={{ marginBottom: '8px' }}>
                    <div style={{ display: 'inline' }}>
                        <span style={{ paddingRight: '6px' }}>{sourceFileLabel}:</span><Input value={obj.source} data-item={i} onChange={(k, e) => this.mountKeyChange(k, e)} style={{ width: '200px' }} />
                        <span style={{ padding: '0 6px' }}>{targetFileLabel}:</span><Input value={obj.destination} data-item={i} onChange={(v, e) => this.mountValueChange(v, e)} style={{ width: '180px' }} />
                        <Button onClick={(e) => this.mountDelete(e)} data-item={i} style={{ marginLeft: '6px' }}>-</Button>
                    </div>
                </div>
            );
        }

        let mountDefaultIndex = mounts.length;
        mountElementList.push((
            <div key={'mount-' + mountDefaultIndex}>
                <div style={{ display: 'inline' }}>
                    <span style={{ paddingRight: '6px' }}>{sourceFileLabel}:</span><Input value={''} data-item={mountDefaultIndex} onChange={(k, e) => this.mountKeyChange(k, e)} style={{ width: '200px' }} />
                    <span style={{ padding: '0 6px' }}>{targetFileLabel}:</span><Input value={''} data-item={mountDefaultIndex} onChange={(v, e) => this.mountValueChange(v, e)} style={{ width: '180px' }} />
                </div>
            </div>
        ));

        let healthConfig = (template.healthConfig === undefined) ? {} : template.healthConfig;
        let healthConfigElementList = [];
        if (template.healthEnable) {
            let test = healthConfig.test;
            let interval = (healthConfig.interval === undefined) ? defaultInterval : healthConfig.interval;
            let startPeriod = (healthConfig.startPeriod === undefined) ? defaultStartPeriod : healthConfig.startPeriod;
            let retries = (healthConfig.retries === undefined) ? defaultRetries : healthConfig.retries;
            let timeout = (healthConfig.timeout === undefined) ? defaultTimeout : healthConfig.timeout;
            healthConfigElementList.push(
                <Form.Item
                  key={template.id + '-health'}
                  {...formItemLayout}
                  required
                  label={`${healthConfigSettingLabel}:`}
                >
                    <div>
                        <div style={{ marginBottom: '8px' }}>
                            <span style={{ paddingRight: '6px' }}>{checkCommandLabel}</span><Input value={test} onChange={test => this.healthConfigFieldChange({ test })} />
                        </div>
                        <div style={{ marginBottom: '8px' }}>
                            <span style={{ paddingRight: '6px' }}>{checkIntervalLabel}</span>
                            <Select value={interval} style={{ width: 300 }} onChange={interval => this.healthConfigFieldChange({ interval })} >
                                <Select.Option value={30}>30秒</Select.Option>
                                <Select.Option value={60}>1分钟</Select.Option>
                                <Select.Option value={120}>2分钟</Select.Option>
                                <Select.Option value={180}>3分钟</Select.Option>
                                <Select.Option value={240}>4分钟</Select.Option>
                                <Select.Option value={300} defaultChecked>5分钟</Select.Option>
                                <Select.Option value={360}>6分钟</Select.Option>
                                <Select.Option value={420}>7分钟</Select.Option>
                                <Select.Option value={480}>8分钟</Select.Option>
                                <Select.Option value={540}>9分钟</Select.Option>
                                <Select.Option value={600}>10分钟</Select.Option>
                            </Select>
                        </div>
                        <div style={{ marginBottom: '8px' }}>
                            <span style={{ paddingRight: '6px' }}>{checkStartPeriodLabel}</span>
                            <Select value={startPeriod} style={{ width: 300 }} onChange={startPeriod => this.healthConfigFieldChange({ startPeriod })} >
                                <Select.Option value={60}>1分钟</Select.Option>
                                <Select.Option value={120}>2分钟</Select.Option>
                                <Select.Option value={180} defaultChecked>3分钟</Select.Option>
                                <Select.Option value={240}>4分钟</Select.Option>
                                <Select.Option value={300}>5分钟</Select.Option>
                                <Select.Option value={360}>6分钟</Select.Option>
                                <Select.Option value={420}>7分钟</Select.Option>
                                <Select.Option value={480}>8分钟</Select.Option>
                                <Select.Option value={540}>9分钟</Select.Option>
                                <Select.Option value={600}>10分钟</Select.Option>
                            </Select>
                        </div>
                        <div style={{ marginBottom: '8px' }}>
                            <span style={{ paddingRight: '6px' }}>{checkTimeoutLabel}</span>
                            <Select value={timeout} style={{ width: 300 }} onChange={timeout => this.healthConfigFieldChange({ timeout })} >
                                <Select.Option value={30} defaultChecked>30秒</Select.Option>
                                <Select.Option value={60}>60秒</Select.Option>
                                <Select.Option value={90}>90秒</Select.Option>
                                <Select.Option value={120}>120秒</Select.Option>
                                <Select.Option value={150}>150秒</Select.Option>
                                <Select.Option value={180}>180秒</Select.Option>
                                <Select.Option value={210}>210秒</Select.Option>
                                <Select.Option value={240}>240秒</Select.Option>
                                <Select.Option value={270}>270秒</Select.Option>
                                <Select.Option value={300}>300秒</Select.Option>
                            </Select>
                        </div>
                        <div style={{ marginBottom: '8px' }}>
                            <span style={{ paddingRight: '6px' }}>{checkRetriesLabel}</span>
                            <Select value={retries} style={{ width: 300 }} onChange={retries => this.healthConfigFieldChange({ retries })} >
                                <Select.Option value={0}>0</Select.Option>
                                <Select.Option value={1}>1</Select.Option>
                                <Select.Option value={2} defaultChecked>2</Select.Option>
                                <Select.Option value={3}>3</Select.Option>
                                <Select.Option value={4}>4</Select.Option>
                                <Select.Option value={5}>5</Select.Option>
                            </Select>
                        </div>
                    </div>
                </Form.Item>
            );
        }

        let configSelectEles = [];
        let configList = template.configList === undefined ? [] : template.configList;
        for (let i = 0; i < configList.length; i++) {
            let config = configList[i];
            configSelectEles.push(<Select.Option value={config.configId} key={config.configId}>{config.configName}</Select.Option>);
        }

        const helpTip = (
            <span>
            <Icon
              type="help"
              size="large"
              style={{ color: '#1DC11D', marginRight: 10, verticalAlign: 'middle' }}
            />
                {appTemplateSetting}
            </span>
        );

        return (
            <Dialog
              className="service-detail-edit-dialog"
              style={{ width: 1000 }}
              title={helpTip}
              visible={dialogVisible}
              footerAlign="center"
              onCancel={() => this.hide()}
              onClose={() => this.hide()}
              onOk={() => this.confirm()}
            >
                <div style={{ textAlign: 'center' }} ><span style={{ color: 'red' }} >{ errors.msg }</span></div>
                <Form.Item
                  required
                  {...formItemLayout}
                  label={`${appNameLabel}:`}
                >
                    <Input value={template.appName} disabled onChange={appName => this.fieldValueChange({ appName })} />
                </Form.Item>

                <Form.Item
                  required
                  {...formItemLayout}
                  label={`${imagePathLabel}:`}
                >
                    <Select value={template.image} style={{ width: 300 }} showSearch onChange={image => this.fieldValueChange({ image })} >
                        {pathEles}
                    </Select>
                </Form.Item>
                <Form.Item
                  {...formItemLayout}
                  label={`${cmdEnabledLabel}:`}
                >
                    <div>
                        <Switch autoWidth size={'small'} defaultChecked={template.cmdEnabled} onChange={this.cmdEnabledChange} />
                    </div>
                </Form.Item>
                {template.cmdEnabled && cmdInfoEles}
                <Form.Item
                  {...formItemLayout}
                  label={`${envSettingLabel}:`}
                  help={'模板默认变量($\{ip}:节点IP，\${shortIp}:IP最后点的数字，\${seq}:发布序号、唯一)'}
                >
                    <div>{envElementList}</div>
                </Form.Item>
                <Form.Item
                  {...formItemLayout}
                  label={`${mountSettingLabel}:`}
                >
                    <div>{mountElementList}</div>
                </Form.Item>
                <Form.Item
                  {...formItemLayout}
                  label={fileSettingLabel}
                >
                    <div>{' '}</div>
                </Form.Item>
                <Form.Item
                  {...fullFormItemLayout}
                  label={' '}
                >
                    <div style={{ textAlign: 'left' }} ><span style={{ color: 'red' }} >{ fileErrors.msg }</span></div>
                    <div>
                        <Form inline>
                            <Form.Item label={`${columnConfigNameLabel}:`}>
                                <Select showSearch value={fileInfo.configId} onChange={configId => this.fileFieldValueChange({ configId })}>
                                    {configSelectEles}
                                </Select>
                            </Form.Item>
                            <Form.Item label={`${columnFilePathLabel}:`}>
                                <Input value={fileInfo.mapperFilePath} onChange={mapperFilePath => this.fileFieldValueChange({ mapperFilePath })} />
                            </Form.Item>
                            <Form.Item label="">
                                <Button
                                  type="primary"
                                  onClick={() => this.addFile()}
                                  style={{ marginRight: 10 }}
                                >
                                    {addFileLabel}
                                </Button>
                            </Form.Item>
                        </Form>
                    </div>
                    <Table
                      dataSource={template.appFileConfigList}
                      locale={{ empty: pubNoData }}
                    >
                        <Column
                          title={columnConfigNameLabel}
                          cell={(value, index, record) => {
                              let configName = record.configName;
                              let configDesc = record.configDesc;
                              return (
                                  <div title={configDesc}>{configName}</div>
                              );
                          }}
                        />
                        <Column title={columnFilePathLabel} dataIndex="mapperFilePath" />
                        <Column
                          title={operation}
                          align="center"
                          cell={(value, index, record) => {
                                return (
                                    <div>
                                        <a onClick={() => this.deleteFileRecord(record)} style={{ marginRight: 5 }} key={record.id + '-delete'}>
                                            {deleteLabel}
                                        </a>
                                    </div>
                                );
                          }}
                        />
                    </Table>
                </Form.Item>
                <Form.Item
                  required
                  {...formItemLayout}
                  label={`${privilegedLabel}:`}
                >
                    <Checkbox defaultChecked checked={template.privileged} onChange={privileged => this.fieldValueChange({ privileged })} >{ 'Privileged' }</Checkbox>
                </Form.Item>
                <Form.Item
                  {...formItemLayout}
                  label={`${containerUserLabel}:`}
                >
                    <Input
                      size="small"
                      value={template.user}
                      onChange={user => this.fieldValueChange({ user })}
                      placeholder={containerUserPlaceholder}
                    />
                </Form.Item>
                <Form.Item
                  required
                  {...formItemLayout}
                  label={`${restartLabel}:`}
                >
                    <Select value={template.restartPolicy} style={{ width: 300 }} onChange={restartPolicy => this.fieldValueChange({ restartPolicy })} >
                        <Select.Option value="default" defaultChecked>default</Select.Option>
                        <Select.Option value="always">always</Select.Option>
                    </Select>
                </Form.Item>
                <Form.Item
                  required
                  {...formItemLayout}
                  label={`${stopTimeoutLabel}:`}
                >
                    <Select value={template.stopWait} style={{ width: 300 }} onChange={stopWait => this.fieldValueChange({ stopWait })} >
                        <Select.Option value={0}>0秒</Select.Option>
                        <Select.Option value={10} defaultChecked>10秒</Select.Option>
                        <Select.Option value={20}>20秒</Select.Option>
                        <Select.Option value={30}>30秒</Select.Option>
                        <Select.Option value={40}>40秒</Select.Option>
                        <Select.Option value={50}>50秒</Select.Option>
                        <Select.Option value={60}>60秒</Select.Option>
                    </Select>
                </Form.Item>
                <Form.Item
                  required
                  {...formItemLayout}
                  label={`${networkModeLabel}:`}
                >
                    <Select value={template.networkMode} style={{ width: 300 }} onChange={networkMode => this.fieldValueChange({ networkMode })} >
                        <Select.Option value="default" defaultChecked>default</Select.Option>
                        <Select.Option value="host">host</Select.Option>
                    </Select>
                </Form.Item>
                {portsElement}
                <Form.Item
                  required
                  {...formItemLayout}
                  label={`${healthCheckAddressLabel}:`}
                >
                    <Input
                      addonTextBefore="http://${ip}:"
                      size="small"
                      value={template.healthCheckUrl}
                      onChange={healthCheckUrl => this.fieldValueChange({ healthCheckUrl })}
                      placeholder={healthCheckAddressPlaceholder}
                    />
                </Form.Item>

                <Form.Item
                  {...formItemLayout}
                  required
                  label={`${healthCheckPathLabel}:`}
                >
                    <Input
                      size="small"
                      value={template.healthCheckPath}
                      onChange={healthCheckPath => this.fieldValueChange({ healthCheckPath })}
                      placeholder={healthCheckPathPlaceholder}
                    />
                </Form.Item>
                <Form.Item
                  {...formItemLayout}
                  required
                  label={`${healthCheckTypeLabel}:`}
                >
                    <Select value={template.healthCheckType} style={{ width: 300 }} onChange={healthCheckType => this.fieldValueChange({ healthCheckType })} >
                        <Select.Option value={1}>UP</Select.Option>
                        <Select.Option value={2}>200</Select.Option>
                        <Select.Option value={3}>TCP</Select.Option>
                    </Select>
                </Form.Item>

                <Form.Item
                  {...formItemLayout}
                  label={`${resourceCpusLabel}:`}
                >
                    <Select value={template.cpus} style={{ width: 300 }} onChange={cpus => this.fieldValueChange({ cpus })} >
                        <Select.Option value={0}>未限制</Select.Option>
                        <Select.Option value={0.5}>0.5core</Select.Option>
                        <Select.Option value={1}>1core</Select.Option>
                        <Select.Option value={1.5}>1.5core</Select.Option>
                        <Select.Option value={2}>2core</Select.Option>
                        <Select.Option value={2.5}>2.5core</Select.Option>
                        <Select.Option value={3}>3core</Select.Option>
                        <Select.Option value={3.5}>3.5core</Select.Option>
                        <Select.Option value={4}>4core</Select.Option>
                        <Select.Option value={4.5}>4.5core</Select.Option>
                        <Select.Option value={5}>5core</Select.Option>
                        <Select.Option value={5.5}>5.5core</Select.Option>
                        <Select.Option value={6}>6core</Select.Option>
                        <Select.Option value={6.5}>6.5core</Select.Option>
                        <Select.Option value={7}>7core</Select.Option>
                        <Select.Option value={7.5}>7.5core</Select.Option>
                        <Select.Option value={8}>8core</Select.Option>
                        <Select.Option value={8.5}>8.5core</Select.Option>
                        <Select.Option value={9}>9core</Select.Option>
                        <Select.Option value={9.5}>9.5core</Select.Option>
                        <Select.Option value={10}>10core</Select.Option>
                    </Select>
                </Form.Item>
                <Form.Item
                  {...formItemLayout}
                  label={`${resourceMemoryLabel}:`}
                >
                    <NumberPicker alwaysShowTrigger value={template.memory} onChange={memory => this.fieldValueChange({ memory })} />
                    <span style={{ marginLeft: '6px' }}>MB</span>
                </Form.Item>

                <Form.Item
                  {...formItemLayout}
                  label={`${healthConfigLabel}:`}
                >
                    <div>
                        <Switch autoWidth size={'small'} defaultChecked={template.healthEnable} onChange={this.healthConfigChange} />
                    </div>
                </Form.Item>
                {template.healthEnable && healthConfigElementList}
            </Dialog>
        );
    }

}

export default AppTemplateDialog;