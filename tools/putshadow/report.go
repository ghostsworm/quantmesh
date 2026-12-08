package main

import (
	_ "embed"
	"io"
	"text/template"
	"time"

	"quantmesh/option/shadow"
)

//go:embed locales/zh-CN.md.tmpl
var markdownZH string

var markdownTemplate = template.Must(template.New("putshadow").Funcs(template.FuncMap{
	"formatTime": func(at time.Time) string { return at.Format(time.RFC3339Nano) },
	"showAmount": showAmount,
}).Parse(markdownZH))

func writeMarkdown(writer io.Writer, report shadow.Report) error {
	return markdownTemplate.Execute(writer, report)
}

func showAmount(amount *string) string {
	if amount == nil {
		return zhUnknownAmount
	}
	return *amount
}
