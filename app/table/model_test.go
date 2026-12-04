package table

import (
	"testing"

	bubbly "gitlab.com/patopest/bubbly/table"
)

func TestParseServiceName(t *testing.T) {
	tests := []struct {
		name     string
		in       string
		instance string
		service  string
		protocol string
		domain   string
	}{
		{
			name:     "normal",
			in:       "Asterix._http._tcp.local.",
			instance: "Asterix",
			service:  "http",
			protocol: "tcp",
			domain:   "local",
		},
		{
			name:     "escaped instance",
			in:       `Resolume\ Arena\ 7\.22\.9\ -\ Webserver\ &\ Rest\ API._http._tcp.local.`,
			instance: "Resolume Arena 7.22.9 - Webserver & Rest API",
			service:  "http",
			protocol: "tcp",
			domain:   "local",
		},
		{
			name:     "no service marker",
			in:       "plainname",
			instance: "plainname",
		},
		{
			name:     "fallback four parts",
			in:       "a.b.c.d",
			instance: "a",
			service:  "b",
			protocol: "c",
			domain:   "d",
		},
		{
			name:     "empty labels",
			in:       "a..c.d",
			instance: "a",
			service:  "",
			protocol: "c",
			domain:   "d",
		},
		{
			name:     "empty labels with underscores",
			in:       "_x..y.z",
			instance: "_x",
			service:  "",
			protocol: "y",
			domain:   "z",
		},
		{
			name:     "empty service label",
			in:       "inst._svc..dom",
			instance: "inst",
			service:  "svc",
			protocol: "",
			domain:   "dom",
		},
		{
			name:     "truncated service",
			in:       "foo._http",
			instance: "foo",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instance, service, protocol, domain := parseServiceName(tt.in)
			if instance != tt.instance || service != tt.service || protocol != tt.protocol || domain != tt.domain {
				t.Fatalf("parseServiceName(%q) = (%q, %q, %q, %q), want (%q, %q, %q, %q)",
					tt.in, instance, service, protocol, domain,
					tt.instance, tt.service, tt.protocol, tt.domain)
			}
		})
	}
}

func TestUnescapeString(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "plain", in: "plain", want: "plain"},
		{name: "escaped space", in: `a\ b`, want: "a b"},
		{name: "decimal escape", in: `a\032b`, want: "a b"},
		{name: "multi decimal escape", in: `\065\066\067`, want: "ABC"},
		{name: "escaped dot", in: `\.`, want: "."},
		{name: "trailing backslash", in: `abc\`, want: `abc\`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := unescapeString(tt.in); got != tt.want {
				t.Fatalf("unescapeString(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestRenderSelectedRowInfoWithoutValue(t *testing.T) {
	m := New()
	m.table = m.table.WithRows([]bubbly.Row{
		bubbly.NewRow(bubbly.RowData{"info": "a=b|c"}),
	})

	if got := m.renderSelectedRow(); got == "" {
		t.Fatal("renderSelectedRow returned empty output")
	}
}
