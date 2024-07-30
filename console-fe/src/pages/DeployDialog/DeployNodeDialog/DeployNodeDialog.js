import {
    ConfigProvider,
    Loading,
    Table,
    Grid,
    Icon,
    Dialog, Button,
} from '@alifd/next';
import React from 'react';
import { request } from '../../../globalLib';
import PropTypes from 'prop-types';

const { Row, Col } = Grid;
const { Column } = Table;

@ConfigProvider.config
class DeployNodeDialog extends React.Component {
    static displayName = 'DeployNodeDialog';

    static propTypes = {
        locale: PropTypes.object,
    };

    constructor(props) {
        super(props);
        this.state = {
            applyId: 0,
            appName: '',
            dialogVisible: false,
            loading: false,
            dataSource: [],
        };
    }

    componentDidMount() {
        this.timer = setInterval(() => {
            this.queryDeployNodeList();
        }, 3000);
    }

    componentWillUnmount() {
        if (this.timer != null) {
            clearInterval(this.timer);
        }
    }

    show(_config = {}) {
        let applyId = _config.applyId;
        let appName = _config.appName;
        this.setState({
            applyId,
            appName,
            loading: true,
            dialogVisible: true,
        });
        setTimeout(() => {
            this.queryDeployNodeList();
        }, 50);

    }

    queryDeployNodeList() {
        const { applyId, dialogVisible } = this.state;
        if (!dialogVisible) {
            return;
        }

        let data = {};
        request({
            url: 'ops/deploy/nodeList?id=' + applyId,
            method: 'GET',
            success: res => {
                if (!res.success) {
                    this.setState({
                        loading: false,
                        dataSource: [],
                    });
                    return;
                }

                let list = res.data;
                let data;
                if (list === undefined || list == null || list.length <= 0) {
                    data = [];
                } else {
                    data = list;
                }

                this.setState({
                    loading: false,
                    dataSource: data
                });
            },
            error: () =>
                this.setState({
                    loading: false,
                    dataSource: []
                }),
        });
    }

    hide = () => {
        this.setState({
            dialogVisible: false,
            loading: false,
            dataSource: [],
        });
    }

    viewLog = record => {
        let id = record.id;
        window.open('#/nodeLogDialog/' + id, '_blank', 'toolbar=no,location=no,directories=no,menubar=no,scrollbars=no,resizable=no,status=no,width=800,height=600');
    }

    render() {
        const { locale = {} } = this.props;
        const {
            pubNoData,
            columnNodeIp,
            columnDeployStatus,
            deployReady,
            deployRunning,
            deploySuccess,
            deployFail,
            columnGmtModified,
            columnOperator,
            viewLog,
        } = locale;

        const { dialogVisible, loading, dataSource, appName } = this.state;

        const helpTip = (
            <span>
            <Icon
              type="help"
              size="large"
              style={{ color: '#1DC11D', marginRight: 10, verticalAlign: 'middle' }}
            />
                {appName}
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
              style={{ width: 800 }}
              title={helpTip}
              visible={dialogVisible}
              footer={footer}
              footerAlign="center"
              onCancel={() => this.hide()}
              onClose={() => this.hide()}
            >
                <Loading shape="flower" style={{ position: 'relative', width: '100%' }} visible={loading} tip="Loading..." color="#333">
                    <Row style={{ padding: 0 }}>
                        <Col span="24" style={{ padding: 0 }}>
                            <Table dataSource={dataSource} locale={{ empty: pubNoData }}>
                              <Column title={columnNodeIp} dataIndex="nodeIp" />
                              <Column
                                title={columnDeployStatus}
                                cell={(value, index, record) => {
                                    let status = record.status;
                                    let show = '';
                                    let color = 'black';
                                    if (status == 1) {
                                        show = deployReady;
                                    } else if (status == 2) {
                                        show = deployRunning;
                                        color = '#cecece';
                                    } else if (status == 3) {
                                        show = deploySuccess;
                                        color = 'green';
                                    } else if (status == 4) {
                                        show = deployFail;
                                        color = 'red';
                                    }
                                    return (<div><font color={color}>{show}</font></div>);
                                }
                                }
                              />
                              <Column title={columnGmtModified} dataIndex="gmtModified" />
                              <Column
                                title={columnOperator}
                                align="center"
                                cell={(value, index, record) => {
                                    return (
                                        <div>
                                            <a onClick={() => this.viewLog(record)} style={{ marginRight: 6 }} key={index + '-v'} title={viewLog}>
                                                <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" fill="currentColor" className="bi bi-file-earmark-text" viewBox="0 0 16 16">
                                                    <path d="M5.5 7a.5.5 0 0 0 0 1h5a.5.5 0 0 0 0-1h-5zM5 9.5a.5.5 0 0 1 .5-.5h5a.5.5 0 0 1 0 1h-5a.5.5 0 0 1-.5-.5zm0 2a.5.5 0 0 1 .5-.5h2a.5.5 0 0 1 0 1h-2a.5.5 0 0 1-.5-.5z" />
                                                    <path d="M9.5 0H4a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h8a2 2 0 0 0 2-2V4.5L9.5 0zm0 1v2A1.5 1.5 0 0 0 11 4.5h2V14a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1V2a1 1 0 0 1 1-1h5.5z" />
                                                </svg>
                                            </a>
                                        </div>
                                    );
                                }
                                }
                              />
                            </Table>
                        </Col>
                    </Row>
                </Loading>
            </Dialog>
        );
    }
}

export default DeployNodeDialog;