package database

import (
	"errors"
	"math"
	"testing"
	"time"
)

func TestHistoryCPUPercent(t *testing.T) {
	for _, tc := range []struct {
		name   string
		local  bool
		load   float64
		sample []float64
		err    error
		want   int
	}{
		{"local router reports zero", true, 0, []float64{29}, nil, 29},
		{"local sample is already a percentage", true, 0.25, []float64{64.8}, nil, 64},
		{"idle local CPU", true, 0.42, []float64{0}, nil, 0},
		{"remote uses router load", false, 0.38, nil, nil, 38},
		{"remote zero stays zero", false, 0, nil, nil, 0},
		{"sampling failed", true, 0.42, []float64{96}, errors.New("sample failed"), 42},
		{"no sample", true, 0.42, nil, nil, 42},
		{"invalid sample", true, 0.42, []float64{math.NaN()}, nil, 42},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sample := func(interval time.Duration, perCPU bool) ([]float64, error) {
				if !tc.local || interval != time.Second || perCPU {
					t.Fatalf("unexpected CPU sampling: local=%v interval=%v perCPU=%v", tc.local, interval, perCPU)
				}
				return tc.sample, tc.err
			}
			if got := historyCPUPercent(tc.load, tc.local, sample); got != tc.want {
				t.Fatalf("got %d, want %d", got, tc.want)
			}
		})
	}
}
