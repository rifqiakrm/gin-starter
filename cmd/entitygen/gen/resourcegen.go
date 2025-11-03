package gen

import (
	"bytes"
	"strings"
	"text/template"
)

// ResourceData holds template data for resource generation.
type ResourceData struct {
	Schema string
	Table  *Table
}

var resourceTemplate = `package resource

import (
	"time"
	"gin-starter/modules/{{.Schema}}/entity"
	"github.com/google/uuid"
)

// {{.Table.NameUpper}}Resource is the API resource for {{.Table.NameUpper}}
type {{.Table.NameUpper}}Resource struct {
{{- range .Table.Columns}}
{{- if not (IsSensitive .Name) }}
	{{.Name | ToCamel}} {{ GoResourceType . }} ` + "`json:\"{{.Name}}\"`" + `
{{- end}}
{{- end}}
}

// Create{{.Table.NameUpper}}Request is the payload to create {{.Table.NameUpper}}
type Create{{.Table.NameUpper}}Request struct {
{{- range .Table.Columns}}
{{- if IncludeInCreate . }}
	{{.Name | ToCamel}} {{ GoRequestType . true }} ` + "`json:\"{{.Name}}\" binding:\"required\"`" + `
{{- end}}
{{- end}}
}

// Update{{.Table.NameUpper}}Request is the payload to update {{.Table.NameUpper}}
type Update{{.Table.NameUpper}}Request struct {
{{- range .Table.Columns}}
{{- if IncludeInUpdate . }}
	{{.Name | ToCamel}} {{ GoRequestType . false }} ` + "`json:\"{{.Name}}\"`" + `
{{- end}}
{{- end}}
}

// New{{.Table.NameUpper}}Resource maps entity.{{.Table.NameUpper}} -> resource.{{.Table.NameUpper}}Resource
func New{{.Table.NameUpper}}Resource(e *entity.{{.Table.NameUpper}}) *{{.Table.NameUpper}}Resource {
	if e == nil {
		return nil
	}
	return &{{.Table.NameUpper}}Resource{
		{{- range .Table.Columns}}
		{{- if not (IsSensitive .Name) }}
		{{.Name | ToCamel}}: {{ MapFromEntity . }},
		{{- end}}
		{{- end}}
	}
}
`

// standalone helper
func isSensitive(name string) bool {
	n := strings.ToLower(name)
	switch n {
	case "password", "otp", "forgot_password_token",
		"created_by", "updated_by", "deleted_by", "deleted_at":
		return true
	default:
		return false
	}
}

func GenerateResource(table *Table) (string, error) {
	toCamel := func(s string) string {
		parts := strings.Split(s, "_")
		for i := range parts {
			word := strings.ToLower(parts[i])
			switch word {
			case "id":
				parts[i] = "ID"
			case "ip":
				parts[i] = "IP"
			case "url":
				parts[i] = "URL"
			case "api":
				parts[i] = "API"
			case "http":
				parts[i] = "HTTP"
			default:
				parts[i] = strings.Title(word)
			}
		}
		return strings.Join(parts, "")
	}

	funcMap := template.FuncMap{
		"ToCamel":     toCamel,
		"IsSensitive": isSensitive,
		"IncludeInCreate": func(col Column) bool {
			lower := strings.ToLower(col.Name)
			if col.PrimaryKey || lower == "created_at" || lower == "updated_at" || lower == "deleted_at" {
				return false
			}
			return !isSensitive(col.Name)
		},
		"IncludeInUpdate": func(col Column) bool {
			lower := strings.ToLower(col.Name)
			if lower == "id" || lower == "created_at" || lower == "updated_at" || lower == "deleted_at" {
				return false
			}
			return !isSensitive(col.Name)
		},
		"GoResourceType": func(col Column) string {
			sqlType := strings.ToUpper(col.Type)
			switch {
			case strings.HasPrefix(sqlType, "UUID"):
				return "string"
			case strings.HasPrefix(sqlType, "VARCHAR"), strings.HasPrefix(sqlType, "TEXT"):
				return "string"
			case strings.HasPrefix(sqlType, "DATE"), strings.HasPrefix(sqlType, "TIMESTAMPTZ"), strings.HasPrefix(sqlType, "TIMESTAMP"):
				return "string"
			case strings.HasPrefix(sqlType, "INT"), strings.HasPrefix(sqlType, "SERIAL"):
				return "int64"
			default:
				return "string"
			}
		},
		"GoRequestType": func(col Column, required bool) string {
			typ := "string"
			sqlType := strings.ToUpper(col.Type)
			switch {
			case strings.HasPrefix(sqlType, "UUID"):
				typ = "string"
			case strings.HasPrefix(sqlType, "VARCHAR"), strings.HasPrefix(sqlType, "TEXT"):
				typ = "string"
			case strings.HasPrefix(sqlType, "DATE"), strings.HasPrefix(sqlType, "TIMESTAMP"), strings.HasPrefix(sqlType, "TIMESTAMPTZ"):
				typ = "string"
			case strings.HasPrefix(sqlType, "INT"), strings.HasPrefix(sqlType, "SERIAL"):
				typ = "int64"
			}
			return typ
		},
		"MapFromEntity": func(col Column) string {
			camel := toCamel(col.Name)
			sqlType := strings.ToUpper(col.Type)
			lowerName := strings.ToLower(col.Name)

			switch {
			case strings.HasPrefix(sqlType, "UUID"):
				if !col.Nullable || col.PrimaryKey {
					return "e." + camel + ".String()"
				}
				return "e." + camel + ".String"

			case strings.HasPrefix(sqlType, "VARCHAR"), strings.HasPrefix(sqlType, "TEXT"):
				if !col.Nullable {
					return "e." + camel
				}
				return "e." + camel + ".String"

			case strings.HasPrefix(sqlType, "DATE"), strings.HasPrefix(sqlType, "TIMESTAMPTZ"), strings.HasPrefix(sqlType, "TIMESTAMP"):
				if lowerName == "created_at" || lowerName == "updated_at" || !col.Nullable {
					return "e." + camel + ".Format(constant.DefaultTimeFormat)"
				}
				return "e." + camel + ".Time.Format(constant.DefaultTimeFormat)"

			case strings.HasPrefix(sqlType, "INT"), strings.HasPrefix(sqlType, "SERIAL"):
				return "e." + camel + ".Int64"

			default:
				return "e." + camel + ".String"
			}
		},
	}

	tmpl, err := template.New("resource").Funcs(funcMap).Parse(resourceTemplate)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, ResourceData{Table: table, Schema: table.Schema}); err != nil {
		return "", err
	}

	return buf.String(), nil
}
