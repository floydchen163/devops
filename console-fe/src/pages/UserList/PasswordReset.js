import React from 'react';
import PropTypes from 'prop-types';
import { Field, Form, Input, Dialog, ConfigProvider } from '@alifd/next';
import './UserList.scss';

const FormItem = Form.Item;

const formItemLayout = {
  labelCol: { fixedSpan: 4 },
  wrapperCol: { span: 19 },
};

@ConfigProvider.config
class PasswordReset extends React.Component {
  static displayName = 'PasswordReset';

  field = new Field(this);

  static propTypes = {
    locale: PropTypes.object,
    visible: PropTypes.bool,
    username: PropTypes.string,
    onCancel: PropTypes.func,
    onOk: PropTypes.func,
  };

  check() {
    const { locale } = this.props;
    const errors = {
      password: locale.passwordError,
      rePassword: locale.rePasswordError,
    };
    const vals = Object.keys(errors).map(key => {
      const val = this.field.getValue(key);
      if (!val) {
        this.field.setError(key, errors[key]);
      }
      return val;
    });
    if (vals.filter(v => v).length !== 2) {
      return null;
    }
    const [password, rePassword] = ['password', 'rePassword'].map(k => this.field.getValue(k));
    if (password !== rePassword) {
      this.field.setError('rePassword', locale.rePasswordError2);
      return null;
    }
    let user = {};
    user.userName = this.props.username;
    user.password = vals[0];
    user.rePassword = vals[1];
    return user;
  }

  render() {
    const { locale } = this.props;
    const { getError } = this.field;
    const { username, onOk, onCancel } = this.props;
    return (
      <>
        <Dialog
          title={locale.resetPassword}
          visible={username !== ''}
          onOk={() => {
            const vals = this.check();
            if (vals) {
              onOk(vals);
            }
          }}
          onClose={onCancel}
          onCancel={onCancel}
          afterClose={() => this.field.reset()}
        >
          <Form style={{ width: 400 }} {...formItemLayout} field={this.field}>
            <FormItem label={locale.username} required>
              <p>{username}</p>
            </FormItem>
            <FormItem label={locale.password} required help={getError('password')}>
              <Input name="password" htmlType="password" placeholder={locale.passwordPlaceholder} />
            </FormItem>
            <FormItem label={locale.rePassword} required help={getError('rePassword')}>
              <Input
                name="rePassword"
                htmlType="password"
                placeholder={locale.rePasswordPlaceholder}
              />
            </FormItem>
          </Form>
        </Dialog>
      </>
    );
  }
}

export default PasswordReset;
