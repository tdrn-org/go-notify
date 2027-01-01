//
// Copyright (c) 2026-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

// Package notify provides a generic interface to send user notifications.
// The actual transport behind (mail, webhook) can be plugged in as needed.
package notify

import (
	"errors"
	"fmt"
	htmltemplate "html/template"
	"reflect"
	"strings"
	texttemplate "text/template"
)

// NamedValue represents a named value pair as found in a parameter object.
type NamedValue struct {
	Name  string
	Value any
}

// DecodeParams decodes a struct object to the contained [NamedValue] pairs.
// If the params object is nil, an empty array is returned.
func DecodeParams(params any) ([]NamedValue, error) {
	if params == nil {
		return []NamedValue{}, nil
	}
	paramsValue := reflect.ValueOf(params)
	if paramsValue.Kind() != reflect.Ptr || paramsValue.Elem().Kind() != reflect.Struct {
		return nil, errors.New("invalid params type; must be pointer to struct")
	}
	structValue := paramsValue.Elem()
	structType := structValue.Type()
	numField := structValue.NumField()
	namedValues := make([]NamedValue, 0, numField)
	for i := range numField {
		field := structType.Field(i)
		namedValues = append(namedValues, NamedValue{Name: field.Name, Value: structValue.Field(i)})
	}
	return namedValues, nil
}

// ExecuteTextTemplate invokes [texttemplat.Execute] using the given template text
// and parameter object.
func ExecuteTextTemplate(text string, params any) (string, error) {
	if params == nil {
		return text, nil
	}
	tmpl, err := texttemplate.New("message").Parse(text)
	if err != nil {
		return "", fmt.Errorf("failed to parse text template (cause: %w)", err)
	}
	buffer := &strings.Builder{}
	err = tmpl.Execute(buffer, params)
	if err != nil {
		return "", fmt.Errorf("failed to execute text template (cause: %w)", err)
	}
	return buffer.String(), nil
}

// ExecuteHTMLTemplate invokes [htmltemplat.Execute] using the given template text
// and parameter object.
func ExecuteHTMLTemplate(html string, params any) (string, error) {
	if params == nil {
		return html, nil
	}
	tmpl, err := htmltemplate.New("message").Parse(html)
	if err != nil {
		return "", fmt.Errorf("failed to parse html template (cause: %w)", err)
	}
	buffer := &strings.Builder{}
	err = tmpl.Execute(buffer, params)
	if err != nil {
		return "", fmt.Errorf("failed to execute html template (cause: %w)", err)
	}
	return buffer.String(), nil
}
