package timesync

import "testing"

func TestFilterOutliersRemovesExtremes(t *testing.T) {
	in := []int64{10, 12, 11, 13, 12, 11, 10000, -9000, 12, 11, 13}
	out := filterOutliers(in)
	for _, v := range out {
		if v == 10000 || v == -9000 {
			t.Fatalf("outlier %d survived filter: %v", v, out)
		}
	}
}

func TestAverage(t *testing.T) {
	if got := average([]int64{1, 2, 3, 4, 5}); got != 3 {
		t.Fatalf("average: got %d want 3", got)
	}
	if got := average(nil); got != 0 {
		t.Fatalf("empty average: got %d want 0", got)
	}
}
