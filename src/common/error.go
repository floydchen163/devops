package common

var (
	ERR_LOGIN = Resp{
		Code: 1301,
		Msg:  "账号/密码错误,请输入正确的账号密码!",
	}

	ERR_REGISTER = Resp{
		Code: 1302,
		Msg:  "没有开启注册通道！",
	}

	ERR_REQ_BIND = Resp{
		Code: 1310,
		Msg:  "传参错误！",
	}

	ERR_REQ_FAKE = Resp{
		Code: 1310,
		Msg:  "非法传参！",
	}
	ERR_REQ_PASSWORD_FAKE = Resp{
		Code: 1310,
		Msg:  "密码更改失败！",
	}
	ERR_RPC = Resp{
		Code: 1311,
		Msg:  "RPC调用失败！",
	}
)

type opsError struct {
	Msg string
}

func OpsError(msg string) *opsError {
	err := opsError{
		Msg: msg,
	}

	return &err
}

func (err *opsError) Error() string {
	return err.Msg
}
