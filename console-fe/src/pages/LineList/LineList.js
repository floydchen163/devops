import React from 'react';
import PropTypes from 'prop-types';
import { request } from '../../globalLib';
import './LineList.scss';
import EditLineDialog from '../LineDialog/EditLineDialog';
import LineAppDialog from '../LineDialog/LineAppDialog';
import LineUserDialog from '../LineDialog/LineUserDialog';
import LineNodeDialog from '../LineDialog/LineNodeDialog';
import LineDeployConfigDialog from '../LineDialog/LineDeployConfigDialog';
import {
    Button,
    Field,
    Form,
    Grid,
    Input,
    Loading,
    Pagination,
    Table,
    Dialog,
    Message,
    ConfigProvider,
} from '@alifd/next';

const FormItem = Form.Item;
const { Row, Col } = Grid;
const { Column } = Table;

@ConfigProvider.config
class LineList extends React.Component {

    static displayName = 'LineList';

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
            lineInput: '',
            dataSource: [],
        };
        this.field = new Field(this);
        this.editLineDialog = React.createRef();
        this.lineAppDialog = React.createRef();
        this.lineUserDialog = React.createRef();
        this.lineNodeDialog = React.createRef();
        this.lineDeployConfigDialog = React.createRef();
    }

    componentDidMount() {
        this.queryLineList();
    }

    deleteLine = (record) => {
        const { deletePrompt, deleteConfirm } = this.props.locale;
        const parameter = [
            `id=${record.id}`,
        ];
        let deleteContent = deleteConfirm + record.serviceLineName;
        Dialog.confirm({
            title: deletePrompt,
            content: deleteContent,
            onOk: () => {
                request({
                    url: `ops/line/delete?${parameter.join('&')}`,
                    method: 'GET',
                    success: (res) => {
                        if (!res.success) {
                            Message.error(res.msg);
                            return;
                        }

                        this.queryLineList();
                    },

                    error: (e) => {
                        Message.error(e);
                    }
                });
            },
        });
    }

    openEditLineDialog = (record) => {
        try {
            let line = record;
            this.editLineDialog.current.getInstance().show(line);
        } catch (error) {}
    }

    queryLineList() {
        const { currentPage, pageSize, lineInput } = this.state;
        let data = {};
        data.pageNum = currentPage;
        data.pageSize = pageSize;
        data.name = lineInput;
        request({
            url: 'ops/line/search',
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

    openLineAppDialog = (record) => {
        try {
            this.lineAppDialog.current.getInstance().show(record);
        } catch (error) {}
    }

    openLineUserDialog = record => {
        try {
            this.lineUserDialog.current.getInstance().show(record);
        } catch (error) {}
    }

    openLineNodeDialog = record => {
        try {
            this.lineNodeDialog.current.getInstance().show(record);
        } catch (error) {}
    }

    openLineDeployTimeConfigDialog = record => {
        try {
            this.lineDeployConfigDialog.current.getInstance().show(record);
        } catch (error) {}
    }

    render() {
        const { locale = {} } = this.props;
        const {
            lineManager,
            lineNameLabel,
            lineNamePlaceholder,
            query,
            pubNoData,
            columnLineName,
            columnCreateTime,
            columnModifiedTime,
            create,
            operation,
            deleteLabel,
            editLabel,
            appLabel,
            userLabel,
            nodeLabel,
            deployTimeLabel,
        } = locale;

        const { lineInput } = this.state;
        const { init, getValue } = this.field;
        this.init = init;
        this.getValue = getValue;
        return (
            <div className="main-container line-management">
                <Loading shape="flower" style={{ position: 'relative', width: '100%', }} visible={this.state.loading} tip="Loading..." color="#333">
                    <h3 className="page-title">
                        <span className="title-item">{lineManager}</span>
                    </h3>
                    <Row className="demo-row" style={{ marginBottom: 10, padding: 0, }}>
                        <Col span="24">
                            <Form inline field={this.field}>
                                <FormItem label={lineNameLabel}>
                                    <Input
                                      placeholder={lineNamePlaceholder}
                                      style={{ width: 200 }}
                                      id={'lineInput'}
                                      value={lineInput}
                                      onChange={lineInput => this.setState({ lineInput })}
                                      onPressEnter={() => this.setState({ currentPage: 1 },
                                          () => this.queryLineList())}
                                    />
                                </FormItem>
                                <FormItem label="">
                                    <Button
                                      type="primary"
                                      onClick={() => this.setState({ currentPage: 1 },
                                          () => this.queryLineList())}
                                      style={{ marginRight: 10 }}
                                    >
                                        {query}
                                    </Button>
                                </FormItem>
                                <FormItem label="" style={{ float: 'right' }}>
                                    {' '}
                                    <Button type="secondary" onClick={() => this.openEditLineDialog()}>
                                        {' '}{create}{' '}
                                    </Button>
                                    {' '}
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
                              <Column title={columnLineName} dataIndex="serviceLineName" />
                              <Column title={columnCreateTime} dataIndex="gmtCreate" />
                              <Column title={columnModifiedTime} dataIndex="gmtModified" />
                              <Column
                                title={operation}
                                align="center"
                                cell={(value, index, record) => {
                                    let line = {};
                                    line.id = record.id;
                                    line.serviceLineName = record.serviceLineName;
                                    return (
                                        <div>
                                            <a onClick={() => this.openEditLineDialog(line)} style={{ marginRight: 5 }}>
                                                {editLabel}
                                            </a>
                                            <a onClick={() => this.deleteLine(record)} style={{ marginRight: 5 }}>
                                                {deleteLabel}
                                            </a>
                                            <a onClick={() => this.openLineAppDialog(record)} style={{ marginRight: 5 }}>
                                                {appLabel}
                                            </a>
                                            <a onClick={() => this.openLineUserDialog(record)} style={{ marginRight: 5 }}>
                                                {userLabel}
                                            </a>
                                            <a onClick={() => this.openLineNodeDialog(record)} style={{ marginRight: 5 }}>
                                                {nodeLabel}
                                            </a>
                                            <a onClick={() => this.openLineDeployTimeConfigDialog(record)} style={{ marginRight: 5 }}>
                                                {deployTimeLabel}
                                            </a>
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
                                  this.setState({ currentPage }, () => this.queryLineList())
                              }
                            />
                        </div>
                    )}
                </Loading>
                <EditLineDialog
                  ref={this.editLineDialog}
                  openLoading={() => this.openLoading()}
                  closeLoading={() => this.closeLoading()}
                  queryLineList={() => this.setState({ currentPage: 1 }, () => this.queryLineList())}
                />
                <LineAppDialog ref={this.lineAppDialog} />
                <LineUserDialog ref={this.lineUserDialog} />
                <LineNodeDialog ref={this.lineNodeDialog} />
                <LineDeployConfigDialog ref={this.lineDeployConfigDialog} />
            </div>
        );
    }
}

export default LineList;