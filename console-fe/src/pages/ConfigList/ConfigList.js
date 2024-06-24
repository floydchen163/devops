import React from 'react';
import PropTypes from 'prop-types';
import { request } from '../../globalLib';
import {
    Button,
    ConfigProvider,
    Form,
    Input,
    Field,
    Loading,
    Table,
    Grid,
    Pagination,
    Dialog,
    Message,
} from '@alifd/next';
import ConfigDialog from '../ConfigDialog';
import CodeMirrorDialog from '../CodeMirrorDialog';
import ConfigAppDialog from '../ConfigAppDialog';

const FormItem = Form.Item;
const { Row, Col } = Grid;
const { Column } = Table;

@ConfigProvider.config
class ConfigList extends React.Component {
    static displayName = 'ConfigList';
    static propTypes = {
        locale: PropTypes.object,
    }

    constructor(props) {
        super(props);
        this.state = {
            loading: false,
            total: 0,
            pageSize: 10,
            currentPage: 1,
            nameInput: '',
            dataSource: [],
        };
        this.field = new Field(this);
        this.configAddDialog = React.createRef();
        this.codeDialog = React.createRef();
        this.configAppDialog = React.createRef();
    }

    componentDidMount() {
        this.queryConfigList();
    }

    queryConfigList = () => {
        const { currentPage, pageSize, nameInput } = this.state;
        let data = {};
        data.pageNum = currentPage;
        data.pageSize = pageSize;
        data.name = nameInput;

        request({
            url: 'ops/config/search',
            method: 'POST',
            dataType: 'json',
            data,
            success: (res) => {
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

    createConfigDialog = () => {
        let config = {};
        config.content = '';
        this.configAddDialog.current.getInstance().show(config);
    }

    editRecord = (record) => {
        let app = {};
        app.url = 'ops/config/get?id=' + record.id;
        app.mode = 'text/plain';
        app.showInfo = record.configName;
        app.id = record.id;
        app.editUrl = 'ops/config/update';
        app.editable = true;
        this.codeDialog.current.getInstance().show(app);
    }

    relationApp = (record) => {
        try {
            this.configAppDialog.current.getInstance().show(record);
        } catch (e) {}
    }

    deleteRecord = (record) => {
        const { deleteRecordPrompt, contentPrompt } = this.props.locale;
        Dialog.confirm({
            title: deleteRecordPrompt,
            content: contentPrompt,
            onOk: () => {
                request({
                    url: 'ops/config/delete?id=' + record.id,
                    method: 'GET',
                    success: (res) => {
                        if (!res.success) {
                            Dialog.error({
                                title: '错误提示',
                                content: res.msg,
                            });
                            return;
                        }
                        this.queryConfigList();
                    },
                    error: () =>
                        this.setState({
                            dataSource: [],
                            total: 0,
                            currentPage: 0,
                        }),
                });
            }
        });
    }

    render() {
        const { locale = {} } = this.props;
        const { currentPage, nameInput } = this.state;

        const {
            configListLabel,
            configNameLabel,
            configNamePlaceholder,
            query,
            create,
            pubNoData,
            columnConfigName,
            columnConfigDesc,
            columnModifiedTime,
            operation,
            editLabel,
            deleteLabel,
            relationAppLabel,
        } = locale;

        const { init, getValue } = this.field;
        this.init = init;
        this.getValue = getValue;

        return (
            <div className="main-container deploy-management">
                <Loading shape="flower" style={{ position: 'relative', width: '100%', }} visible={this.state.loading} tip="Loading..." color="#333">
                    <h3 className="page-title">
                        <span className="title-item">{configListLabel}</span>
                    </h3>
                    <Row className="demo-row" style={{ marginBottom: 10, padding: 0, }}>
                        <Col span="24">
                            <Form inline field={this.field}>
                                <FormItem label={configNameLabel}>
                                    <Input
                                      placeholder={configNamePlaceholder}
                                      style={{ width: 200 }}
                                      value={nameInput}
                                      onChange={nameInput => this.setState({ nameInput })}
                                      onPressEnter={() => this.setState({ currentPage: 1 },
                                          () => this.queryConfigList())}
                                    />
                                </FormItem>
                                <FormItem label="">
                                    <Button
                                      type="primary"
                                      onClick={() => this.setState({ currentPage: 1 },
                                          () => this.queryConfigList())}
                                      style={{ marginRight: 10 }}
                                    >
                                        {query}
                                    </Button>
                                </FormItem>
                                <FormItem label="" style={{ float: 'right' }}>
                                    {' '}
                                    <Button type="secondary" onClick={() => this.createConfigDialog()}>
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
                                <Column title={columnConfigName} dataIndex="configName" />
                                <Column
                                  title={columnConfigDesc}
                                  cell={(value, index, record) => {
                                      let desc = record.configDesc;
                                      if (desc.length > 20) {
                                          desc = desc.substring(0, 20) + '...';
                                      }
                                      return (<div title={record.configDesc}>{desc}</div>);
                                  }
                                  }
                                />
                                <Column title={columnModifiedTime} dataIndex="gmtModified" />
                                <Column
                                  title={operation}
                                  align="center"
                                  cell={(value, index, record) => {
                                      let ops = [];
                                      ops.push(
                                          <a onClick={() => this.editRecord(record)} style={{ marginRight: 5 }} key={record.id + '-edit'}>
                                              {editLabel}
                                          </a>
                                      );
                                      ops.push(
                                          <a onClick={() => this.deleteRecord(record)} style={{ marginRight: 5 }} key={record.id + '-delete'}>
                                              {deleteLabel}
                                          </a>
                                      );
                                      ops.push(
                                          <a onClick={() => this.relationApp(record)} style={{ marginRight: 5 }} key={record.id + '-relation'}>
                                              {relationAppLabel}
                                          </a>
                                      );
                                      return (<div>{ops}</div>);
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
                                  this.setState({ currentPage }, () => this.queryConfigList())
                            }
                            />
                        </div>
                    )}
                </Loading>
                <ConfigDialog
                  ref={this.configAddDialog}
                  callback={() => this.setState({ currentPage, nameInput }, () => this.queryConfigList())}
                />
                <CodeMirrorDialog
                  ref={this.codeDialog}
                  confirm={() => this.setState({ currentPage, nameInput }, () => this.queryConfigList())}
                />
                <ConfigAppDialog ref={this.configAppDialog} />
            </div>
        );

    }
}

export default ConfigList;