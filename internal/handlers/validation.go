package handlers

import (
	"fmt"
	"log/slog"
	"reflect"
	"regexp"
	"strings"

	"test_green_api/internal/common"

	"github.com/go-playground/validator/v10"
)

// Глобальный валидатор — создаётся один раз
var validate *validator.Validate

func init() {
	validate = validator.New(validator.WithRequiredStructEnabled())
	addCustomValidations(validate)
}

func (h *Handler) ValidateBodyRequest(payload interface{}) []*common.ValidationError {
	var errors []*common.ValidationError

	err := validate.Struct(payload) // ← используем глобальный validate
	if err != nil {
		validationErrors, ok := err.(validator.ValidationErrors)
		if ok {
			reflected := reflect.Indirect(reflect.ValueOf(payload))

			for _, validationError := range validationErrors {
				field, _ := reflected.Type().FieldByName(validationError.StructField())
				jsonField := field.Tag.Get("json")
				if jsonField == "" || jsonField == "-" {
					jsonField = strings.ToLower(validationError.StructField())
				}

				condition := validationError.Tag()
				param := validationError.Param() // параметр проверки, если есть

				errorMessage := fmt.Sprintf("'%s' haven't pass validation '%s'", jsonField, condition)
				if param != "" {
					errorMessage += fmt.Sprintf(" (%s)", param)
				}

				switch condition {
				case "eqfield":
					paramField, _ := reflected.Type().FieldByName(param)
					jsonParamField := paramField.Tag.Get("json")
					if jsonParamField == "" || jsonParamField == "-" {
						jsonParamField = strings.ToLower(validationError.StructField())
					}
					errorMessage = fmt.Sprintf("Field '%s' must be equal to field '%s'", jsonField, jsonParamField)
				}

				currentValidationError := common.ValidationError{
					Error:     errorMessage,
					Field:     jsonField,
					Condition: condition,
				}
				errors = append(errors, &currentValidationError)
			}
		}
	}
	return errors
}

func addCustomValidations(validate *validator.Validate) {
	// ── 1. wachatid  ─────────────────────────────────────────────────────
	chatIdRegex := regexp.MustCompile(`^(\d{10,15}@c\.us|\d{18,}(-\d{4,})?@g\.us)$`)

	err := validate.RegisterValidation("wachatid", func(fl validator.FieldLevel) bool {
		val := strings.TrimSpace(fl.Field().String())
		return val != "" && chatIdRegex.MatchString(val)
	})
	if err != nil {
		slog.Error("failed to register chatId validation", "error", err)
		return
	}

	// ── 2. alphanumext ───────────────────────────────────────────────────
	// Разрешены: a-z A-Z 0-9   . _ - ( ) [ ] + , ' не очень жесткая проверка, но пойдет
	alphanumExtRegex := regexp.MustCompile(`^.*[a-zA-Z0-9._\-\(\)\[\]\+,']+$`)

	err = validate.RegisterValidation("alphanumext", func(fl validator.FieldLevel) bool {
		val := fl.Field().String() // здесь обычно НЕ trim, чтобы не пропускать пробелы в начале/конце
		if val == "" {
			return true // пусть omitempty или required решают
		}
		return alphanumExtRegex.MatchString(val)
	})
	if err != nil {
		slog.Error("failed to register alphanumext validation", "error", err)
		return
	}
}
