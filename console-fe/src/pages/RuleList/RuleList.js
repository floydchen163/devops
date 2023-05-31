import React from 'react';
import PropTypes from 'prop-types';
import { request } from '../../globalLib';
import './RuleList.scss';

import {
    Button,
    Field,
    Form,
    Grid,
    Input,
    Loading,
    Pagination,
    Table,
    ConfigProvider, Dialog, Message,
} from '@alifd/next';
import ForbiddenDialog from '../ForbiddenDialog';

const FormItem = Form.Item;
const { Row, Col } = Grid;
const { Column } = Table;

@ConfigProvider.config
class RuleList extends React.Component {

    static displayName = 'RuleList';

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
            ruleInput: '',
            dataSource: [],
        };
        this.field = new Field(this);
        this.forbiddenDialog = React.createRef();
    }

    componentDidMount() {
        this.queryRuleList();
    }

    queryRuleList() {
        const { currentPage, pageSize, ruleInput } = this.state;
        let data = {};
        data.pageNum = currentPage;
        data.pageSize = pageSize;
        data.name = ruleInput;
        request({
            url: 'ops/rule/search',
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

    openForbiddenDialog = () => {
        let info = {};
        this.forbiddenDialog.current.getInstance().show(info);
    }

    delete = (record) => {
        const { deletePrompt, deleteConfirm } = this.props.locale;
        const parameter = [
            `id=${record.id}`,
        ];
        let deleteContent = deleteConfirm + record.ruleName;
        Dialog.confirm({
            title: deletePrompt,
            content: deleteContent,
            onOk: () => {
                request({
                    url: `ops/rule/delete?${parameter.join('&')}`,
                    method: 'GET',
                    success: (res) => {
                        if (!res.success) {
                            Message.error(res.msg);
                            return;
                        }

                        this.queryRuleList();
                    },

                    error: (e) => {
                        Message.error(e);
                    }
                });
            },
        });
    }

    render() {
        const { locale = {} } = this.props;
        const {
            ruleManager,
            ruleNameLabel,
            ruleNamePlaceholder,
            query,
            pubNoData,
            columnRuleName,
            columnCreateTime,
            columnModifiedTime,
            columnFromDate,
            columnEndDate,
            operation,
            deleteLabel,
            create,
        } = locale;

        const { ruleInput, currentPage } = this.state;
        const { init, getValue } = this.field;
        this.init = init;
        this.getValue = getValue;
        return (
            <div className="main-container app-management">
                <Loading shape="flower" style={{ position: 'relative', width: '100%', }} visible={this.state.loading} tip="Loading..." color="#333">
                    <h3 className="page-title">
                        <span className="title-item">{ruleManager}</span>
                    </h3>
                    <Row className="demo-row" style={{ marginBottom: 10, padding: 0, }}>
                        <Col span="24">
                            <Form inline field={this.field}>
                                <FormItem label={ruleNameLabel}>
                                    <Input
                                      placeholder={ruleNamePlaceholder}
                                      style={{ width: 200 }}
                                      value={ruleInput}
                                      onChange={ruleInput => this.setState({ ruleInput })}
                                      onPressEnter={() => this.setState({ currentPage: 1 },
                                          () => this.queryRuleList())}
                                    />
                                </FormItem>
                                <FormItem label="">
                                    <Button
                                      type="primary"
                                      onClick={() => this.setState({ currentPage: 1 },
                                          () => this.queryRuleList())}
                                      style={{ marginRight: 10 }}
                                    >
                                        {query}
                                    </Button>
                                </FormItem>
                                <FormItem label="" style={{ float: 'right' }}>
                                    {' '}
                                    <Button type="secondary" onClick={() => this.openForbiddenDialog()}>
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
                              <Column title={columnRuleName} dataIndex="ruleName" />
                              <Column title={columnFromDate} dataIndex="fromDate" />
                              <Column title={columnEndDate} dataIndex="endDate" />
                              <Column title={columnCreateTime} dataIndex="gmtCreate" />
                              <Column title={columnModifiedTime} dataIndex="gmtModified" />
                              <Column
                                title={operation}
                                align="center"
                                cell={(value, index, record) => {
                                    return (
                                        <div>
                                            <a onClick={() => this.delete(record)} style={{ marginRight: 5 }}>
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
                                  this.setState({ currentPage }, () => this.queryRuleList())
                              }
                            />
                        </div>
                    )}
                </Loading>
                <ForbiddenDialog
                  ref={this.forbiddenDialog}
                  openLoading={() => this.openLoading()}
                  closeLoading={() => this.closeLoading()}
                  queryRuleList={() => this.setState({ currentPage }, () => this.queryRuleList())}
                />
            </div>
        );
    }
}

export default RuleList;