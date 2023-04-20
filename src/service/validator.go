package service

import (
	"github.com/go-playground/locales/zh"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	zhTran "github.com/go-playground/validator/v10/translations/zh"
)

type ErrorCallback func(msg string)

func Validate(model interface{}, callback ErrorCallback) bool {
	v := validator.New()
	uni := ut.New(zh.New())
	trans, _ := uni.GetTranslator("zh")
	zhTran.RegisterDefaultTranslations(v, trans)
	ve := v.Struct(model)
	if ve != nil {
		errs := ve.(validator.ValidationErrors)
		for _, err := range errs {
			callback(err.Translate(trans))
			return false
		}
	}
	return true
}
