package query

import "testing"

// TestCopyArgs checks that copies of a query do not share args,
// so a Where on one copy cannot change the args of another.
func TestCopyArgs(t *testing.T) {
	// Build the query directly as New requires a database
	base := &Query{tablename: "users", primarykey: "id"}
	base.Where("a=?", 1).Where("b=?", 2).Where("c=?", 3) // leaves spare capacity in args

	a := base.Copy().Where("user_id=?", "user_a")
	b := base.Copy().Where("user_id=?", "user_b")

	if len(base.args) != 3 {
		t.Fatalf("base args changed: %v", base.args)
	}
	if a.args[3] != "user_a" || b.args[3] != "user_b" {
		t.Fatalf("copies share args: a:%v b:%v", a.args, b.args)
	}
}

// TestWhereArgs checks that Where does not keep the caller's slice,
// so appending to the query cannot write into it.
func TestWhereArgs(t *testing.T) {
	callerArgs := make([]interface{}, 1, 4)
	callerArgs[0] = 1

	q := &Query{tablename: "users", primarykey: "id"}
	q.Where("a=?", callerArgs...).Where("b=?", 2)

	if callerArgs[:2][1] != nil {
		t.Fatalf("Where wrote into the caller's args: %v", callerArgs[:2])
	}
}
