package introspect

import (
	"strconv"
	"strings"

	"github.com/sword-demon/goframe-rbac-template/app/codegen/internal/schema"
)

// canonicalDefault removes the dialect's spelling differences from a column
// default. MySQL reports a decimal default as `0.00` and PostgreSQL as `0`;
// both must reach the spec as the same literal, or the two dialects would
// generate different request tags and form values.
func canonicalDefault(column schema.Column) schema.Column {
	if !column.HasDefault {
		return column
	}
	switch schema.KindOf(column.DBType) {
	case schema.KindFloat:
		if number, err := strconv.ParseFloat(strings.TrimSpace(column.Default), 64); err == nil {
			column.Default = strconv.FormatFloat(number, 'g', -1, 64)
		}
	case schema.KindInt, schema.KindInt64:
		if number, err := strconv.ParseInt(strings.TrimSpace(column.Default), 10, 64); err == nil {
			column.Default = strconv.FormatInt(number, 10)
		}
	}
	return column
}
