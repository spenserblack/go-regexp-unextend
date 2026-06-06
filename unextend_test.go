package unextend

import "testing"

func TestUnextend(t *testing.T) {
	tests := []struct {
		name string
		expr string
		want string
	}{
		{
			name: "It removes unescaped whitespace",
			expr: `abc
				   |123`,
			want: "abc|123",
		},
		{
			name: "It keeps escaped whitespace",
			expr: `abc\n\ |123`,
			want: `abc\n\ |123`,
		},
		{
			name: "It removes comments",
			expr: `# This matches "abc"
				   abc
				   # This matches 123
				   |123`,
			want: `abc|123`,
		},
		{
			name: "Escaped comments are retained",
			expr: `\# This comment is escaped`,
			// NOTE The `#` is escaped, but the spaces are not
			want: `\#Thiscommentisescaped`,
		},
		{
			name: "Spaces in brackets are kept",
			expr: ` [ ] `,
			want: `[ ]`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Unextend(tt.expr); got != tt.want {
				t.Fatalf(`got = %q, want %q`, got, tt.want)
			}
		})
	}
}
