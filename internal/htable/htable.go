package htable
type Table struct { buckets [][]string; count int; load float64 }
func New(n int) *Table { return &Table{buckets: make([][]string, n), load: 0.75} }
func (t *Table) maybeGrow() {
	if float64(t.count) >= float64(len(t.buckets))*t.load {
		nb := make([][]string, len(t.buckets)*2)
		for i, b := range t.buckets {
			for _, k := range b { nb[i%len(nb)] = append(nb[i%len(nb)], k) }
		}
		t.buckets = nb
	}
}
func (t *Table) Insert(key string) {
	t.maybeGrow()
	i := len(key) % len(t.buckets)
	t.buckets[i] = append(t.buckets[i], key)
	t.count++
}
func (t *Table) BucketCount() int { return len(t.buckets) }
