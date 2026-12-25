# {{ .Title }}
{{ if .HasAbout }}
### About

{{ range .About }}{{ . }}
{{ end }}{{ end }}{{ if .HasConstants }}
### Constants

{{ range .Constants }}* {{ mdCode (printf "%s = %s" .Name .Value) }} {{ .UnitedDesc }}{{ if not .IsUnknown }} (_{{ .TypeName 0 }}_){{ end }}
{{ end }}{{ end }}{{ if .HasVariables }}
### Global Variables

{{ range .Variables }}* {{ mdCode (printf "%s = %s" .Name .Value) }} {{ .UnitedDesc }}{{ if not .IsUnknown }} (_{{ .TypeName 0 }}_){{ end }}
{{ end }}{{ end }}{{ if .HasMethods }}
### Methods

{{ range .Methods }}`{{ .Name }}` - {{ .UnitedDesc }}
{{ range .Arguments }}* {{ .Index }}: {{ .Desc }}{{ if not .IsUnknown }} (_{{ .TypeName 0 }}_){{ end }}{{ if .IsOptional }} [Optional]{{ end }}
{{ end }}{{ if .ResultCode }}* **Code:** 0 - ok, 1 - not ok
{{ end }}{{ if .HasEcho }}* **Echo:** {{ .ResultEcho.UnitedDesc }}{{ if not .ResultEcho.IsUnknown }} (_{{ .ResultEcho.TypeName 0 }}_){{ end }}
{{ end }}{{ if .HasExample }}* **Example:**
  ```
{{ range .Example }}  {{ . }}
{{ end }}  ```
{{ end }}{{ end }}{{ end }}
