import { Button, ConfigProvider, Dialog, Form, Icon, Input } from '@alifd/next';
import React from 'react';
import PropTypes from 'prop-types';
import './ViewDeployDialog.scss';

@ConfigProvider.config
class ViewDeployDialog extends React.Component {

    static displayName = 'ViewDeployDialog';

    static propTypes = {
        locale: PropTypes.object,
    };

    constructor(props) {
        super(props);
        this.state = {
            deployInfo: {},
            dialogVisible: false,
        };
    }

    hide = () => {
        this.setState({ dialogVisible: false });
    }

    show(_deployInfo) {
        let deployInfo = _deployInfo;
        this.setState({ deployInfo, dialogVisible: true });
    }

    getFormItemLayout = () => ({
        labelCol: { span: 3 },
        wrapperCol: { span: 20 },
    });

    render() {
        const formItemLayout = this.getFormItemLayout();
        const { dialogVisible, deployInfo } = this.state;
        const { locale = {} } = this.props;
        const {
            viewTitleLabel,
            deployDescLabel,
            rejectReasonLabel,
        } = locale;

        const helpTip = (
            <span>
            <Icon
              type="help"
              size="large"
              style={{ color: '#1DC11D', marginRight: 10, verticalAlign: 'middle' }}
            />
                {viewTitleLabel}
            </span>
        );

        const footer = (
            <div className={'next-dialog-right'}>
                <Button className={'next-btn next-medium next-btn-normal  next-dialog-btn'} onClick={() => this.hide()}>取消</Button>
            </div>
        );

        let formItemList = [];
        let rejectReason = deployInfo.rejectReason;
        let description = deployInfo.description;
        let id = deployInfo.id;
        formItemList.push(
            <Form.Item
              {...formItemLayout}
              key={'desc-' + id}
              label={`${deployDescLabel}:`}
            >
                <Input.TextArea
                  htmlType={'text'}
                  multiple
                  rows={5}
                  disabled
                  value={description}
                />
            </Form.Item>
        );

        if (rejectReason !== undefined && rejectReason != '') {
            formItemList.push(
                <Form.Item
                  key={'reject-reason-' + id}
                  {...formItemLayout}
                  label={`${rejectReasonLabel}:`}
                >
                    <Input.TextArea
                      htmlType={'text'}
                      multiple
                      rows={5}
                      disabled
                      value={rejectReason}
                    />
                </Form.Item>
            );
        }

        return (
            <Dialog
              className="service-detail-edit-dialog"
              style={{ width: 600 }}
              title={helpTip}
              visible={dialogVisible}
              footerAlign="center"
              footer={footer}
              onCancel={() => this.hide()}
              onClose={() => this.hide()}
            >
              <Form>
                  {formItemList}
              </Form>
            </Dialog>
        );
    }
}

export default ViewDeployDialog;