import {
    ConfigProvider,
    Loading,
    Table,
    Grid,
    Icon,
    Dialog,
} from '@alifd/next';
import React from 'react';
import { request } from '../../../globalLib';
import PropTypes from 'prop-types';

const { Row, Col } = Grid;
const { Column } = Table;

@ConfigProvider.config
class LineAppDialog extends React.Component {
    static displayName = 'LineAppDialog';

    static propTypes = {
        locale: PropTypes.object,
    };

    constructor(props) {
        super(props);
        this.state = {
            lineId: 0,
            dialogVisible: false,
            loading: false,
            dataSource: [],
        };
    }

    show(_line = {}) {
        this.setState({
            lineId: _line,
            loading: true,
            dialogVisible: true,
        });
        setTimeout(() => {
            this.queryLineAppList();
        }, 80);

    }

    queryLineAppList() {
        const { lineId } = this.state;
        let data = {};
        request({
            url: 'ops/line/apps?id=' + lineId,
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
            lineAppsTip,
        } = locale;

        const { dialogVisible, loading, dataSource } = this.state;

        const helpTip = (
            <span>
            <Icon
              type="help"
              size="large"
              style={{ color: '#1DC11D', marginRight: 10, verticalAlign: 'middle' }}
            />
                {lineAppsTip}
            </span>
        );

        return (
            <Dialog
              className="service-detail-edit-dialog"
              style={{ width: 600 }}
              title={helpTip}
              visible={dialogVisible}
              footerAlign="center"
              onCancel={() => this.hide()}
              onClose={() => this.hide()}
            >
                <Loading shape="flower" style={{ position: 'relative', width: '100%' }} visible={loading} tip="Loading..." color="#333">
                    <Row style={{ padding: 0 }}>
                        <Col span="24" style={{ padding: 0 }}>
                            <Table dataSource={dataSource} locale={{ empty: pubNoData }}>
                              <Column title={columnAppName} dataIndex="appName" />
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

export default LineAppDialog;