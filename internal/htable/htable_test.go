package htable_test
import ("testing"; "github.com/LYH2263/go-htable-load/internal/htable")
func TestGrowOnLoad(t *testing.T) {
	tbl := htable.New(2)
	tbl.Insert("a"); tbl.Insert("b"); tbl.Insert("c")
	if tbl.BucketCount() < 4 { t.Fatalf("buckets=%d", tbl.BucketCount()) }
}
