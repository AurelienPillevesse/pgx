package pgx

import (
	"reflect"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

type namedCacheTestStruct struct {
	ID int32
}

func TestLookupNamedStructFieldsCacheIsBounded(t *testing.T) {
	count := func() int {
		n := 0
		namedStructFieldMap.Range(func(_, _ any) bool {
			n++
			return true
		})
		return n
	}

	before := count()
	// Each column name normalizes to the ID field, but is a distinct cache key.
	for i := range 5000 {
		name := "i" + strings.Repeat("_", i) + "d"
		_, err := lookupNamedStructFields(
			reflect.TypeFor[namedCacheTestStruct](),
			[]pgconn.FieldDescription{{Name: name}},
		)
		if err != nil {
			t.Fatal(err)
		}
	}
	if growth := count() - before; growth > 4096 {
		t.Fatalf("named struct field cache grew by %d entries, want at most 4096", growth)
	}
}
