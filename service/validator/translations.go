package validator

import (
	ut "github.com/go-playground/universal-translator"
)

func timingTransZh(ut ut.Translator) error {
	return ut.Add("timing", "{0}输入的时间不符合要求", true)
}

func studentNumberTransZh(ut ut.Translator) error {
	return ut.Add("studentno", "{0}必须为11位数字", true)
}
