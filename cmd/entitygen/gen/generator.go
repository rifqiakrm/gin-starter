package gen

import (
	"bytes"
	"strings"
	"text/template"
)

var entityTemplate = `package entity

import (
	"database/sql"
	"github.com/google/uuid"
	commonEntity "gin-starter/entity"
)

const (
	{{.Name | ToLowerCamel}}TableName = "{{.Schema}}.{{.Name}}"
)

// {{.NameUpper}} entity
type {{.NameUpper}} struct {
{{- range .Columns}}
{{- if not (IsAuditable .Name) }}
	{{.Name | ToCamel}} {{ GoType . }} ` + "`json:\"{{.Name}}\"`" + `
{{- end}}
{{- end}}
	{{- if not .IsView }}
	commonEntity.Auditable
{{- end}}
}

// TableName define table name of the struct
func (m *{{.NameUpper}}) TableName() string {
	return {{.Name | ToLowerCamel}}TableName
}

{{- if not .IsView }}
// New{{.NameUpper}} constructor
func New{{.NameUpper}}(/* TODO: args */) *{{.NameUpper}} {
	return &{{.NameUpper}}{}
}
{{- end}}
`

// GenerateEntity renders Go code for a table
func GenerateEntity(table *Table) (string, error) {
	funcMap := template.FuncMap{
		"ToCamel": func(s string) string {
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
		},
		"ToLowerCamel": func(s string) string {
			parts := strings.Split(s, "_")
			for i := range parts {
				parts[i] = strings.Title(strings.ToLower(parts[i]))
			}
			camel := strings.Join(parts, "")
			if len(camel) > 0 {
				camel = strings.ToLower(camel[:1]) + camel[1:]
			}
			return camel
		},
		"GoType": func(col Column) string {
			sqlType := strings.ToUpper(col.Type)
			nullable := col.Nullable
			switch {
			case strings.HasPrefix(sqlType, "UUID"):
				return "uuid.UUID"
			case strings.HasPrefix(sqlType, "VARCHAR"), strings.HasPrefix(sqlType, "TEXT"):
				if nullable {
					return "sql.NullString"
				}
				return "string"
			case strings.HasPrefix(sqlType, "DATE"), strings.HasPrefix(sqlType, "TIMESTAMPTZ"):
				if nullable {
					return "sql.NullTime"
				}
				return "time.Time"
			case strings.HasPrefix(sqlType, "INT"):
				if nullable {
					return "sql.NullInt64"
				}
				return "int64"
			case strings.HasPrefix(sqlType, "SERIAL"):
				if nullable {
					return "sql.NullInt64"
				}
				return "int64"
			default:
				return "string"
			}
		},
		"IsAuditable": func(name string) bool {
			switch strings.ToLower(name) {
			case "created_at", "updated_at", "deleted_at",
				"created_by", "updated_by", "deleted_by":
				return true
			}
			return false
		},
	}

	tmpl, err := template.New("entity").Funcs(funcMap).Parse(entityTemplate)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, table); err != nil {
		return "", err
	}

	return buf.String(), nil
}
