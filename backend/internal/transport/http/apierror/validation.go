package apierror

import (
	"errors"
	"fmt"

	"github.com/go-playground/validator/v10"
)

func ValidationMessage(err error) string {
	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		e := ve[0] // chỉ lấy lỗi đầu tiên
		field := e.Field()
		switch e.Tag() {
		case "required":
			return fmt.Sprintf("%s không được để trống", field)
		case "email":
			return fmt.Sprintf("%s không đúng định dạng email", field)
		case "min":
			return fmt.Sprintf("%s tối thiểu %s ký tự", field, e.Param())
		case "max":
			return fmt.Sprintf("%s tối đa %s ký tự", field, e.Param())
		case "gt":
			return fmt.Sprintf("%s phải lớn hơn %s", field, e.Param())
		case "oneof":
			return fmt.Sprintf("%s chỉ được là: %s", field, e.Param())
		}
	}
	return err.Error()
}
