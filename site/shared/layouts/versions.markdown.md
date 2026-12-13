{{- /* /versions/ as Markdown: the text of content/versions.md and the table of versions.html. */ -}}
{{ partial "docs/markdown.html" . }}
| Version | Newest release | Released | Docs |{{ if site.Params.releaseURL }} Release notes |{{ end }}
|---|---|---|---|{{ if site.Params.releaseURL }}---|{{ end }}
{{- range $v := partial "docs/versions.html" . }}{{ if ne .name "next" }}
| {{ .short }}{{ if .latest }} (latest){{ end }} | {{ .patch }} | {{ .date }} | {{ partial "docs/markdown-link.html" (dict "page" $ "link" .docs) }} |
{{- with site.Params.releaseURL }} {{ partial "docs/markdown-link.html" (dict "page" $ "link" (replace . "{version}" $v.patch | strings.TrimSpace)) }} |{{ end }}
{{- end }}{{ end }}
