// Code generated from BOOK.org by make tangle. DO NOT EDIT.

package form

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync"

	"github.com/go-playground/validator/v10"
)

// checkTags runs the tag rules of each used field that parsed, and records their errors.
func (sf structFields) checkTags(rv reflect.Value, fm *Form) error {
	for _, fd := range sf.fields {
		if fd.rules == "" || !fm.Used(fd.input) || fm.Malformed(fd.input) {
			continue
		}
		msgs, err := sf.failures(rv, fd, fm)
		if err != nil {
			return err
		}
		for _, msg := range msgs {
			fm.AddError(fd.input, msg)
		}
	}
	return nil
}

// failures returns the messages of the field's failing rules, in the tag's order.
func (sf structFields) failures(rv reflect.Value, fd field, fm *Form) ([]string, error) {
	if sf.blank(rv, fd, fm) {
		if fd.required() {
			return []string{fd.requiredMessage()}, nil
		}
		return nil, nil // the other rules check a value the client sent
	}
	var msgs []string
	for _, rule := range ruleUnits(fd.rules) {
		msg, err := runRules(rv.Field(fd.index).Interface(), rule)
		if err != nil {
			return nil, err
		}
		if msg != "" {
			msgs = append(msgs, msg)
		}
	}
	return msgs, nil
}

// ruleUnits splits a tag into the rules that run alone, without required.
// A dive keeps the rules after it, since they check the elements.
//
//	required,min=1,dive,email    min=1 | dive,email
func ruleUnits(rules string) []string {
	var units []string
	parts := strings.Split(rules, ",")
	for i, rule := range parts {
		switch rule {
		case "required":
		case "dive", "keys":
			return append(units, strings.Join(parts[i:], ","))
		default:
			units = append(units, rule)
		}
	}
	return units
}

// blank reports whether the field holds nothing the client sent: an empty text, list or group.
func (sf structFields) blank(rv reflect.Value, fd field, fm *Form) bool {
	switch {
	case fd.list:
		return rv.Field(fd.index).Len() == 0
	case fd.value != "":
		for _, other := range sf.fields {
			if other.input == fd.input && rv.Field(other.index).Bool() {
				return false
			}
		}
		return true
	case fd.kind == reflect.Bool && !fd.pointer:
		return !rv.Field(fd.index).Bool() // an unchecked box
	}
	return fm.Blank(fd.input)
}

// requiredMessage is the error of a required field left blank, by the kind of its input.
func (fd field) requiredMessage() string {
	switch {
	case isList(fd.input):
		return "must have at least one selected"
	case fd.kind == reflect.Bool && !fd.pointer:
		return "must be selected"
	}
	return messages["required"]
}

// required reports whether the field's rules include required.
func (fd field) required() bool {
	return slices.Contains(strings.Split(fd.rules, ","), "required")
}

// validatorOf returns the package's validator, made on the first call.
var validatorOf = sync.OnceValue(func() *validator.Validate { return validator.New() })

// runRules returns the message of the first rule the value fails, or an error for a rule the validator cannot run.
func runRules(value any, rules string) (msg string, err error) {
	defer func() {
		if r := recover(); r != nil { // the validator panics on a rule it does not know
			msg, err = "", fmt.Errorf("form: the rules %q: %v", rules, r)
		}
	}()
	err = validatorOf().Var(value, rules)
	var failed validator.ValidationErrors
	if errors.As(err, &failed) && len(failed) > 0 {
		return message(failed[0]), nil
	}
	return "", err
}

// messages turns a failed rule into a validation error, by the rule's tag.
var messages = map[string]string{
	"required": "is required",
	"email":    "must be an email address",
	"url":      "must be a URL",
	"oneof":    "must be one of %s",
	"min":      "must be at least %s",
	"max":      "must be at most %s",
	"len":      "must be %s",
	"gte":      "must be at least %s",
	"lte":      "must be at most %s",
	"gt":       "must be more than %s",
	"lt":       "must be less than %s",
}

// countedMessages turns a failed length rule on a text or a list into a validation error.
var countedMessages = map[string]string{
	"min": "must have at least %s %s",
	"max": "must have at most %s %s",
	"len": "must have exactly %s %s",
}

// message turns a failed rule into its validation error, "is invalid" for a rule without one.
func message(fe validator.FieldError) string {
	if unit := unitOf(fe.Kind(), fe.Param()); unit != "" {
		if format, ok := countedMessages[fe.Tag()]; ok {
			return fmt.Sprintf(format, fe.Param(), unit)
		}
	}
	format, ok := messages[fe.Tag()]
	switch {
	case !ok:
		return "is invalid"
	case strings.Contains(format, "%s"):
		return fmt.Sprintf(format, fe.Param())
	}
	return format
}

// unitOf names what a length rule counts for the kind, or empty for a number.
func unitOf(k reflect.Kind, n string) string {
	unit := map[reflect.Kind]string{reflect.String: "character", reflect.Slice: "value"}[k]
	if unit != "" && n != "1" {
		unit += "s"
	}
	return unit
}
