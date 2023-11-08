import {
    Button,
    ConfigProvider,
    Field,
    Form,
    Input,
    Loading,
    Pagination,
    Grid,
    Table,
} from '@alifd/next';
import React from 'react';
import PropTypes from 'prop-types';
import { request } from '../../globalLib';

const FormItem = Form.Item;
const { Row, Col } = Grid;
const { Column } = Table;

@ConfigProvider.config
class UserAppList extends React.Component {

    static displayName = 'UserAppList';

    static propTypes = {
        locale: PropTypes.object,
    };

    constructor(props) {
        super(props);
        this.state = {
            loading: false,
            total: 0,
            pageSize: 10,
            currentPage: 1,
            appInput: '',
            dataSource: [],
        };
        this.field = new Field(this);
    }

    componentDidMount() {
        this.queryAppList();
    }

    queryAppList() {
        const { currentPage, pageSize, appInput } = this.state;
        let data = {};
        data.pageNum = currentPage;
        data.pageSize = pageSize;
        data.name = appInput;
        request({
            url: 'ops/app/userSearch',
            method: 'POST',
            dataType: 'json',
            data,
            success: res => {
                if (!res.success) {
                    return;
                }

                let pageData = res.data;
                let list = pageData.list;
                let data;
                if (list === undefined || list == null || list.length <= 0) {
                    data = [];
                } else {
                    data = list;
                }

                this.setState({
                    dataSource: data,
                    total: pageData.total,
                });
            },
            error: () =>
                this.setState({
                    dataSource: [],
                    total: 0,
                    currentPage: 0,
                }),
        });
    }

    render() {
        const { locale = {} } = this.props;
        const {
            appManager,
            appNameLabel,
            appNamePlaceholder,
            query,
            pubNoData,
            columnAppName,
            columnServiceLineName,
            columnServiceName,
            columnCreateTime,
            columnModifiedTime,
            operation,
        } = locale;

        const { appInput, currentPage } = this.state;
        const { init, getValue } = this.field;
        this.init = init;
        this.getValue = getValue;
        return (
            <div className="main-container app-management">
                <Loading shape="flower" style={{ position: 'relative', width: '100%', }} visible={this.state.loading} tip="Loading..." color="#333">
                    <h3 className="page-title">
                        <span className="title-item">{appManager}</span>
                    </h3>
                    <Row className="demo-row" style={{ marginBottom: 10, padding: 0, }}>
                        <Col span="24">
                            <Form inline field={this.field}>
                                <FormItem label={appNameLabel}>
                                    <Input
                                      placeholder={appNamePlaceholder}
                                      style={{ width: 200 }}
                                      value={appInput}
                                      onChange={appInput => this.setState({ appInput })}
                                      onPressEnter={() => this.setState({ currentPage: 1 },
                                          () => this.queryAppList())}
                                    />
                                </FormItem>
                                <FormItem label="">
                                    <Button
                                      type="primary"
                                      onClick={() => this.setState({ currentPage: 1 },
                                          () => this.queryAppList())}
                                      style={{ marginRight: 10 }}
                                    >
                                        {query}
                                    </Button>
                                </FormItem>
                            </Form>
                        </Col>
                    </Row>
                    <Row style={{ padding: 0 }}>
                        <Col span="24" style={{ padding: 0 }}>
                            <Table
                              dataSource={this.state.dataSource}
                              locale={{ empty: pubNoData }}
                            >
                                <Column title={columnAppName} dataIndex="appName" />
                                <Column title={columnServiceLineName} dataIndex="serviceLineName" />
                                <Column title={columnServiceName} dataIndex="serviceName" />
                                <Column title={columnCreateTime} dataIndex="gmtCreate" />
                                <Column title={columnModifiedTime} dataIndex="gmtModified" />
                                <Column
                                  title={operation}
                                  align="center"
                                  cell={(value, index, record) => {
                                        let app = {};
                                        app.id = record.id;
                                        app.serviceLineName = record.serviceLineName;
                                        app.appName = record.appName;
                                        app.serviceName = record.serviceName;
                                        if (record.serviceLineId > 0) {
                                            app.serviceLineId = record.serviceLineId;
                                        }
                                        return (
                                            <div>
                                                ok
                                            </div>
                                        );
                                    }
                                    }
                                />
                            </Table>
                        </Col>
                    </Row>
                    {this.state.total > this.state.pageSize && (
                        <div
                          style={{
                              marginTop: 10,
                              textAlign: 'right',
                          }}
                        >
                            <Pagination
                              current={this.state.currentPage}
                              total={this.state.total}
                              pageSize={this.state.pageSize}
                              onChange={currentPage =>
                                  this.setState({ currentPage }, () => this.queryAppList())
                            }
                            />
                        </div>
                    )}
                </Loading>
            </div>
        );
    }
}

export default UserAppList;