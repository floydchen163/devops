import {
    ConfigProvider,
    Loading,
    Table,
    Grid,
    Icon,
    Dialog, Button,
} from '@alifd/next';
import React from 'react';
import { request } from '../../globalLib';
import PropTypes from 'prop-types';

const { Row, Col } = Grid;
const { Column } = Table;

@ConfigProvider.config
class ConfigAppDialog extends React.Component {
    static displayName = 'ConfigAppDialog';

    static propTypes = {
        locale: PropTypes.object,
    };

    constructor(props) {
        super(props);
        this.state = {
            configId: 0,
            configName: '',
            dialogVisible: false,
            loading: false,
            dataSource: [],
        };
    }

    show(_config = {}) {
        let configId = _config.id;
        let configName = _config.configName;
        this.setState({
            configId,
            configName,
            loading: true,
            dialogVisible: true,
        });
        setTimeout(() => {
            this.queryConfigAppList();
        }, 80);

    }

    queryConfigAppList() {
        const { configId } = this.state;
        let data = {};
        request({
            url: 'ops/config/apps?id=' + configId,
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
        });
    }

    render() {
        const { locale = {} } = this.props;
        const {
            pubNoData,
            columnAppName,
            columnCreateTime,
            columnModifiedTime,
            configAppsTip,
        } = locale;

        const { dialogVisible, loading, dataSource, configName } = this.state;

        const helpTip = (
            <span>
            <Icon
              type="help"
              size="large"
              style={{ color: '#1DC11D', marginRight: 10, verticalAlign: 'middle' }}
            />
                {configAppsTip + '-' + configName}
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
                              <Column
                                title={columnAppName}
                                cell={(value, index, record) => {
                                    let appName = record.appName;
                                    let showAppName = appName;
                                    if (appName.length > 20) {
                                        showAppName = appName.substring(0, 20) + '...';
                                    }
                                    return (
                                        <div title={appName}>{showAppName}</div>
                                    );
                                    }
                              }
                              />
                              <Column title={columnCreateTime} dataIndex="gmtCreate" />
                              <Column title={columnModifiedTime} dataIndex="gmtModified" />
                            </Table>
                        </Col>
                    </Row>
                </Loading>
            </Dialog>
        );
    }
}

export default ConfigAppDialog;