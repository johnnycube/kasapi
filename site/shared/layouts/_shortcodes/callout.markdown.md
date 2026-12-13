{{- /* Hextra's callout in the Markdown of a page: a quotation. Its type is an icon on the page; here the word, where it warns. */ -}}
{{- $label := index (dict "warning" "**Warning:** " "error" "**Error:** " "important" "**Important:** ") (.Get "type" | default "") | default "" -}}
{{- range $i, $line := split (strings.TrimSpace .InnerDeindent) "\n" }}{{ if $i }}
{{ end }}{{ strings.TrimRight " " (printf "> %s%s" (cond (eq $i 0) $label "") $line) }}{{ end -}}
