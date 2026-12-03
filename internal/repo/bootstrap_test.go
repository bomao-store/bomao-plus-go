package repo

import "testing"

func TestHasExecutableSQL(t *testing.T) {
	cases := []struct {
		name string
		sql  string
		want bool
	}{
		{
			name: "only line and block comments",
			sql:  "-- hello\n# mysql comment\n/* block comment */\n   \n",
			want: false,
		},
		{
			name: "create table",
			sql:  "CREATE TABLE IF NOT EXISTS t (id INT);",
			want: true,
		},
		{
			name: "comments then statement",
			sql:  "-- header\nCREATE TABLE IF NOT EXISTS t (id INT);\n",
			want: true,
		},
		{
			name: "block comment then insert",
			sql:  "/* seed */ INSERT IGNORE INTO t (id) VALUES (1);",
			want: true,
		},
		{
			name: "empty",
			sql:  " \n\t ",
			want: false,
		},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			if got := hasExecutableSQL(item.sql); got != item.want {
				t.Fatalf("hasExecutableSQL(%q) = %v, want %v", item.sql, got, item.want)
			}
		})
	}
}

func TestCoreTablesNotEmpty(t *testing.T) {
	if len(coreTables) == 0 {
		t.Fatal("coreTables must not be empty")
	}
	for _, table := range coreTables {
		if table == "" {
			t.Fatal("coreTables contains an empty name")
		}
	}
}
