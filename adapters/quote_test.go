package adapters

import "testing"

// TestQuoteField checks names are quoted and any quotes within them doubled,
// so a name cannot end the quoting and add its own sql
func TestQuoteField(t *testing.T) {
	tests := []struct {
		db       Database
		name     string
		expected string
	}{
		{&PostgresqlAdapter{Adapter: &Adapter{}}, `users`, `"users"`},
		{&PostgresqlAdapter{Adapter: &Adapter{}}, `a"=1;--`, `"a""=1;--"`},
		{&MysqlAdapter{Adapter: &Adapter{}}, "users", "`users`"},
		{&MysqlAdapter{Adapter: &Adapter{}}, "a`=1;--", "`a``=1;--`"},
	}

	for _, test := range tests {
		got := test.db.QuoteField(test.name)
		if got != test.expected {
			t.Errorf("QuoteField(%q) = %s, expected %s", test.name, got, test.expected)
		}
	}
}
