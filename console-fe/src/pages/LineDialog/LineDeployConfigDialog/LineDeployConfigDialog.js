import {
    ConfigProvider,
    Loading,
    Table,
    Grid,
    Icon,
    Dialog,
    Button,
    Form,
    Select,
    TimePicker2,
} from '@alifd/next';
import React from 'react';
import { request } from '../../../globalLib';
import PropTypes from 'prop-types';

const { Row, Col } = Grid;
const { Column } = Table;

@ConfigProvider.config
class LineDeployConfigDialog extends React.Component {
    static displayName = 'LineDeployConfigDialog';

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
            postData: {
                weekDay: 1,
            },
            errors: {},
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
            this.queryLineDeployConfigList();
        }, 80);

    }

    getFormItemLayout = () => ({
        labelCol: { span: 2 },
        wrapperCol: { span: 18 },
    });

    queryLineDeployConfigList() {
        const { lineId } = this.state;
        let data = {};
        request({
            url: 'ops/line/fetchDeployTimeConfigs?id=' + lineId,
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

    fieldValueChange = (e) => {
        const { postData = {} } = this.state;
        this.setState({
            postData: Object.assign({}, postData, e),
        });
    }

    timeValueChange = (e) => {
        let data = e.data;
        let fromTime = data[0] && data[0].format('HH:mm:ss');
        let toTime = data[1] && data[1].format('HH:mm:ss');
        const { postData, lineId = {} } = this.state;
        let rangeValue = [fromTime, toTime];
        this.setState({
            postData: Object.assign(postData, { fromTime }, { toTime }, { lineId }, { rangeValue }),
        });
    }

    createDeployTime = () => {
        const { postData = {} } = this.state;
        request({
            url: 'ops/line/addDeployTimeConfig',
            method: 'POST',
            data: postData,
            dataType: 'json',
            success: res => {
                if (!res.success) {
                    this.setState({
                        errors: res,
                    });
                    return;
                }
                this.setState({
                    errors: {},
                    postData: {
                        weekDay: 1,
                    },
                });
                this.queryLineDeployConfigList();
            },
            error: (res) => {
                this.setState({
                    errors: res.error,
                });
            }
        });
    }

    hide = () => {
        this.setState({
            dialogVisible: false,
            loading: false,
            errors: {},
            dataSource: [],
            postData: {
                weekDay: 1,
            },
        });
    }

    deleteLineDeployConfig = (record) => {
        request({
            url: 'ops/line/deleteDeployTimeConfig?id=' + record.id,
            method: 'GET',
            success: res => {
                if (!res.success) {
                    this.setState({
                        errors: res,
                    });
                    return;
                }
                this.setState({
                    errors: {},
                    postData: {
                        weekDay: 1,
                    },
                });
                this.queryLineDeployConfigList();
            },
            error: (res) => {
                this.setState({
                    errors: res.error,
                });
            }
        });
    }

    render() {
        const { locale = {} } = this.props;
        const {
            pubNoData,
            columnWeekday,
            monLabel,
            tueLabel,
            wedLabel,
            thuLabel,
            friLabel,
            satLabel,
            sunLabel,
            columnDeployFromTimeLabel,
            columnDeployToTimeLabel,
            columnModifiedTime,
            lineDeployConfigTip,
            columnDeployTimeLabel,
            operation,
            deleteLabel,
            create,
        } = locale;

        const { dialogVisible, loading, dataSource, serviceLineName, errors, postData } = this.state;
        const helpTip = (
            <span>
            <Icon
              type="help"
              size="large"
              style={{ color: '#1DC11D', marginRight: 10, verticalAlign: 'middle' }}
            />
                {lineDeployConfigTip + '-' + serviceLineName}
            </span>
        );

        const footer = (
            <div className={'next-dialog-right'}>
                <Button className={'next-btn next-medium next-btn-normal  next-dialog-btn'} onClick={() => this.hide()}>取消</Button>
            </div>
        );

        let weekdayList = [
            { weekday: 1, label: monLabel },
            { weekday: 2, label: tueLabel },
            { weekday: 3, label: wedLabel },
            { weekday: 4, label: thuLabel },
            { weekday: 5, label: friLabel },
            { weekday: 6, label: satLabel },
            { weekday: 0, label: sunLabel }
        ];
        let weekdayEleList = [];
        weekdayList.forEach(item => {
            weekdayEleList.push(<Select.Option value={item.weekday} key={item.weekday}>{item.label}</Select.Option>);
        });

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
                            <div style={{ textAlign: 'left' }} ><span style={{ color: 'red' }} >{ errors.msg }</span></div>
                            <Form inline>
                              <Form.Item
                                required
                                label={`${columnWeekday}:`}
                              >
                                  <Select value={postData.weekDay} onChange={weekDay => this.fieldValueChange({ weekDay })}>
                                      {weekdayEleList}
                                  </Select>
                              </Form.Item>
                              <Form.Item
                                required
                                label={`${columnDeployTimeLabel}:`}
                              >
                                  <TimePicker2.RangePicker value={postData.rangeValue} onChange={data => this.timeValueChange({ data })} />
                              </Form.Item>
                              <Form.Item>
                                  <Button type="primary" onClick={() => this.createDeployTime()}>
                                      {' '}{create}{' '}
                                  </Button>
                              </Form.Item>
                            </Form>
                        </Col>
                    </Row>
                    <Row style={{ padding: 0 }}>
                        <Col span="24" style={{ padding: 0 }}>
                            <Table dataSource={dataSource} locale={{ empty: pubNoData }}>
                              <Column
                                title={columnWeekday}
                                cell={(value, index, record) => {
                                    let weekday = record.weekDay;
                                    let weekdayShowLabel = '';
                                    if (weekday === 1) {
                                        weekdayShowLabel = monLabel;
                                    } else if (weekday === 2) {
                                        weekdayShowLabel = tueLabel;
                                    } else if (weekday === 3) {
                                        weekdayShowLabel = wedLabel;
                                    } else if (weekday === 4) {
                                        weekdayShowLabel = thuLabel;
                                    } else if (weekday === 5) {
                                        weekdayShowLabel = friLabel;
                                    } else if (weekday === 6) {
                                        weekdayShowLabel = satLabel;
                                    } else {
                                        weekdayShowLabel = sunLabel;
                                    }
                                    return (
                                        <div>{weekdayShowLabel}</div>
                                    );
                                    }
                              }
                              />
                              <Column title={columnDeployFromTimeLabel} dataIndex="fromTime" />
                              <Column title={columnDeployToTimeLabel} dataIndex="toTime" />
                              <Column title={columnModifiedTime} dataIndex="gmtModified" />
                              <Column
                                title={operation}
                                align="center"
                                cell={(value, index, record) => {
                                    return (
                                            <div>
                                                <a onClick={() => this.deleteLineDeployConfig(record)} style={{ marginRight: 5 }}>
                                                    {deleteLabel}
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

export default LineDeployConfigDialog;