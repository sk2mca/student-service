{{- define "student-service.name" -}}
student-service
{{- end }}

{{- define "student-service.fullname" -}}
{{ include "student-service.name" . }}
{{- end }}