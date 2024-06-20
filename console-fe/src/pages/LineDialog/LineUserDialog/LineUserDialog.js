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
class LineUserDialog extends React.Component {
    static displayName = 'LineUserDialog';

    static propTypes = {
        locale: PropTypes.object,
    };

    constructor(props) {
        super(props);
        this.state = {
            lineId: 0,
            serviceLineName: '',
            dialogVisible: false,
            loading: false,
            dataSource: [],
        };
    }

    show(_line = {}) {
        let lineId = _line.id;
        let serviceLineName = _line.serviceLineName;
        this.setState({
            lineId,
            serviceLineName,
            loading: true,
            dialogVisible: true,
        });
        setTimeout(() => {
            this.queryLineUserList();
        }, 80);

    }

    queryLineUserList() {
        const { lineId } = this.state;
        let data = {};
        request({
            url: 'ops/line/user?id=' + lineId,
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
            columnUserName,
            columnRealName,
            columnCreateTime,
            columnStatus,
            unlockUserStatusLabel,
            lockUserStatusLabel,
            lineUserTip,
        } = locale;

        const { dialogVisible, loading, dataSource, serviceLineName } = this.state;

        const helpTip = (
            <span>
            <Icon
              type="help"
              size="large"
              style={{ color: '#1DC11D', marginRight: 10, verticalAlign: 'middle' }}
            />
                {lineUserTip + '-' + serviceLineName}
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
                              <Column title={columnUserName} dataIndex="userName" />
                              <Column title={columnRealName} dataIndex="realName" />
                              <Column
                                title={columnStatus}
                                cell={(value, index, record) => {
                                    let userStatus = record.status;
                                    let showStatus = (userStatus !== undefined && userStatus == 1) ? unlockUserStatusLabel : lockUserStatusLabel;
                                    return (
                                        <div>{showStatus}</div>
                                    );
                                }
                                }
                              />
                              <Column title={columnCreateTime} dataIndex="gmtCreate" />
                            </Table>
                        </Col>
                    </Row>
                </Loading>
            </Dialog>
        );
    }
}

export default LineUserDialog;