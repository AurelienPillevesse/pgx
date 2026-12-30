package pgtype

import "testing"

// Encoding values for many distinct (unregistered) OIDs must not grow the
// memoized encode plan cache without bound.
func TestMemoizedEncodePlansBoundedByOID(t *testing.T) {
	m := NewMap()

	for oid := uint32(100000); oid < 110000; oid++ {
		if plan := m.PlanEncode(oid, TextFormatCode, "x"); plan == nil {
			t.Fatalf("PlanEncode(%d) returned nil plan", oid)
		}
	}

	if got := len(m.memoizedEncodePlans); got > 1024 {
		t.Fatalf("memoizedEncodePlans retained %d OID entries after 10000 distinct OIDs, want <= 1024", got)
	}

	// Plans must still be produced after the cache has been cleared.
	if plan := m.PlanEncode(TextOID, TextFormatCode, "x"); plan == nil {
		t.Fatal("PlanEncode(TextOID) returned nil plan")
	}
}
