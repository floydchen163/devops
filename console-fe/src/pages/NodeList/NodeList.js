import React from 'react';
import PropTypes from 'prop-types';
import { request } from '../../globalLib';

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
    ConfigProvider, Select,
} from '@alifd/next';

import NodeDialog from '../NodeDialog';

const FormItem = Form.Item;
const { Row, Col } = Grid;
const { Column } = Table;

@ConfigProvider.config
class NodeList extends React.Component {

    static displayName = 'NodeList';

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
            nameInput: '',
            serviceLineId: 0,
            dataSource: [],
            serviceLines: [],
        };
        this.field = new Field(this);
        this.nodeDialog = React.createRef();
    }

    componentDidMount() {
        this.queryNodeList();
        this.queryServiceLines();
    }

    queryServiceLines = () => {
        let data = {};
        data.pageNum = 1;
        data.pageSize = 500;
        request({
            url: 'ops/line/search',
            method: 'POST',
            data,
            dataType: 'json',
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

                let serviceLines = data;
                this.setState({
                    serviceLines,
                });
            },
            error: () =>
                this.setState({
                    serviceLines: [],
                }),
        });
    }

    deleteNode = (record) => {
        const { deletePrompt, deleteConfirm } = this.props.locale;
        const parameter = [
            `id=${record.id}`,
        ];
        let deleteContent = deleteConfirm + record.nodeName;
        Dialog.confirm({
            title: deletePrompt,
            content: deleteContent,
            onOk: () => {
                request({
                    url: `/ops/node/delete?${parameter.join('&')}`,
                    method: 'GET',
                    success: (res) => {
                        if (!res.success) {
                            Message.error(res.msg);
                            return;
                        }

                        this.queryNodeList();
                    },

                    error: (e) => {
                        Message.error(e);
                    }
                });
            },
        });
    }

    openNodeDialog = () => {
        try {
            let nodeInfo = {};
            this.nodeDialog.current.getInstance().show(nodeInfo);
        } catch (error) {}
    }

    queryNodeList() {
        const { currentPage, pageSize, nameInput, serviceLineId } = this.state;
        let data = {};
        data.pageNum = currentPage;
        data.pageSize = pageSize;
        data.name = nameInput;
        data.serviceLineId = serviceLineId;
        request({
            url: 'ops/node/list',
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

    viewNode = (record) => {
        location.href = '#/node/' + record.id + '/' + record.nodeName;
    }

    editNode = (record) => {
        try {
            let nodeInfo = {};
            nodeInfo.id = record.id;
            let serviceLineIds = [];
            let lines = record.serviceLines;
            for (let i = 0; i < lines.length; i++) {
                serviceLineIds.push(lines[i].serviceLineId);
            }
            nodeInfo.serviceLineIds = serviceLineIds;
            nodeInfo.url = record.url;
            this.nodeDialog.current.getInstance().show(nodeInfo);
        } catch (error) {}
    }

    render() {
        const { locale = {} } = this.props;
        const {
            nodeManager,
            nodeNameLabel,
            nodePlaceholder,
            query,
            pubNoData,
            columnNodeNameLabel,
            columnUrlLabel,
            columnIpLabel,
            columnResourcesLabel,
            columnCpuLabel,
            columnMemoryLabel,
            columnContainerLabel,
            columnModifiedTimeLabel,
            columnRunningLabel,
            columnPausedLabel,
            columnStopLabel,
            columnImagesLabel,
            columnMachineLabel,
            create,
            operation,
            deleteLabel,
            columnCoreVersion,
            columnApiVersion,
            columnStatusLabel,
            nodeDetailLabel,
            columnServiceLineLabel,
            nodeEditLabel,
        } = locale;

        const { nameInput, currentPage, serviceLines } = this.state;
        const { init, getValue } = this.field;
        this.init = init;
        this.getValue = getValue;

        let selectList = [];
        selectList.push(<Select.Option value={0} key={0}>ALL</Select.Option>);
        serviceLines.forEach(item => {
            selectList.push(<Select.Option value={item.id} key={item.id}>{item.serviceLineName}</Select.Option>);
        });

        return (
            <div className="main-container user-management">
                <Loading shape="flower" style={{ position: 'relative', width: '100%', }} visible={this.state.loading} tip="Loading..." color="#333">
                    <h3 className="page-title">
                        <span className="title-item">{nodeManager}</span>
                    </h3>
                    <Row className="demo-row" style={{ marginBottom: 10, padding: 0, }}>
                        <Col span="24">
                            <Form inline field={this.field}>
                                <FormItem label={nodeNameLabel}>
                                    <Input
                                      placeholder={nodePlaceholder}
                                      style={{ width: 200 }}
                                      value={nameInput}
                                      onChange={nameInput => this.setState({ nameInput })}
                                      onPressEnter={() => this.setState({ currentPage: 1 },
                                          () => this.queryNodeList())}
                                    />
                                </FormItem>
                                <Form.Item label={`${columnServiceLineLabel}:`}>
                                    <Select style={{ width: 200 }} onChange={serviceLineId => this.setState({ serviceLineId })} defaultValue={0}>
                                        {selectList}
                                    </Select>
                                </Form.Item>
                                <FormItem label="">
                                    <Button
                                      type="primary"
                                      onClick={() => this.setState({ currentPage: 1 },
                                          () => this.queryNodeList())}
                                      style={{ marginRight: 10 }}
                                    >
                                        {query}
                                    </Button>
                                </FormItem>
                                <FormItem label="" style={{ float: 'right' }}>
                                    {' '}
                                    <Button type="secondary" onClick={() => this.openNodeDialog()}>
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
                              <Column title={columnNodeNameLabel} dataIndex="nodeName" />
                              <Column title={columnIpLabel} dataIndex="ip" />
                              <Column title={columnUrlLabel} dataIndex="url" />
                              <Column
                                title={columnContainerLabel}
                                cell={(value, index, record) => {
                                    let containerShow = '';
                                    containerShow = containerShow + columnRunningLabel + ':' + record.containerRunning + '\n';
                                    containerShow = containerShow + columnPausedLabel + ':' + record.containerPaused + '\n';
                                    containerShow = containerShow + columnStopLabel + ':' + record.containerStop + '\n';
                                    containerShow = containerShow + columnImagesLabel + ':' + record.images;
                                    return (
                                        <div style={{ whiteSpace: 'pre' }}>{containerShow}</div>
                                    );
                                  }
                                }
                              />
                              <Column
                                title={columnResourcesLabel}
                                cell={(value, index, record) => {
                                    let resourceShow = '';
                                    let memTotal = record.memoryTotal;
                                    let show = parseFloat((memTotal / (1024 * 1024 * 1024))).toFixed(2) + 'G';
                                    resourceShow = resourceShow + columnCpuLabel + ':' + record.cpus + '\n';
                                    resourceShow = resourceShow + columnMemoryLabel + ':' + show;
                                    return (
                                        <div style={{ whiteSpace: 'pre' }}>{resourceShow}</div>
                                    );
                                  }
                                  }
                              />
                              <Column
                                title={columnMachineLabel}
                                cell={(value, index, record) => {
                                    let info = '';
                                    info = info + columnCoreVersion + ':' + record.kernelVersion + '\n';
                                    info = info + columnApiVersion + ':' + record.serverVersion + '\n';
                                    return (
                                        <div style={{ whiteSpace: 'pre' }}>{info}</div>
                                    );
                                }
                                }
                              />
                              <Column title={columnStatusLabel} dataIndex="statusStr" />
                              <Column
                                title={columnServiceLineLabel}
                                cell={(value, index, record) => {
                                      let serviceLines = record.serviceLines;
                                      let serviceLineEls = [];
                                      for (let i = 0; i < serviceLines.length; i++) {
                                          let serviceLine = serviceLines[i].serviceLineName;
                                          if (serviceLine.length > 30) {
                                              serviceLine = serviceLine.substring(0, 30) + '...';
                                          }
                                          serviceLineEls.push(<div key={i}>{serviceLine}</div>);
                                      }

                                      return (
                                          <div>{serviceLineEls}</div>
                                      );
                                  }
                                  }
                              />
                              <Column title={columnModifiedTimeLabel} dataIndex="gmtModifiedStr" />
                              <Column
                                title={operation}
                                align="center"
                                cell={(value, index, record) => {
                                    return (
                                        <div>
                                            <a onClick={() => this.viewNode(record)} style={{ marginRight: 5 }}>
                                                {nodeDetailLabel}
                                            </a>
                                            <a onClick={() => this.editNode(record)} style={{ marginRight: 5 }}>
                                                {nodeEditLabel}
                                            </a>
                                            <a onClick={() => this.deleteNode(record)} style={{ marginRight: 5 }}>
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
                                  this.setState({ currentPage }, () => this.queryNodeList())
                              }
                            />
                        </div>
                    )}
                </Loading>
                <NodeDialog
                  ref={this.nodeDialog}
                  serviceLines={serviceLines}
                  openLoading={() => this.openLoading()}
                  closeLoading={() => this.closeLoading()}
                  queryNodeList={() => this.setState({ currentPage: 1 }, () => this.queryNodeList())}
                />
            </div>
        );
    }
}

export default NodeList;