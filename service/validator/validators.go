package validator

import (
	"regexp"
	"time"

	"github.com/go-playground/validator/v10"
)

var studentPattern = regexp.MustCompile("^[0-9]{11}$")

func studentNumber(fl validator.FieldLevel) bool {
	return studentPattern.MatchString(fl.Field().String())
}

func timing(fl validator.FieldLevel) bool {
	if date, ok := fl.Field().Interface().(time.Time); ok {
		today := time.Now()
		if today.After(date) {
			return false
		}
	}
	return true
}
