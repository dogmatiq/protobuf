package metricsgrpc_test

import (
	"testing"

	. "github.com/dogmatiq/protobuf/metricsgrpc"
	"google.golang.org/protobuf/proto"
)

func TestCurrentCount_Combine(t *testing.T) {
	count := func(n uint64) *CurrentCount {
		return CurrentCount_builder{Count: n}.Build()
	}

	cases := []struct {
		Name        string
		X, Other    *CurrentCount
		WantCombine *CurrentCount
	}{
		{"both present", count(2), count(3), count(5)},
		{"nil receiver", nil, count(3), count(3)},
		{"nil argument", count(2), nil, count(2)},
		{"both nil", nil, nil, count(0)},
	}

	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			x := proto.Clone(tc.X).(*CurrentCount)
			other := proto.Clone(tc.Other).(*CurrentCount)

			got := x.Combine(other)

			if !proto.Equal(got, tc.WantCombine) {
				t.Fatalf("unexpected result: got %v, want %v", got, tc.WantCombine)
			}
			if !proto.Equal(x, tc.X) || !proto.Equal(other, tc.Other) {
				t.Fatalf("inputs changed: got %v and %v", x, other)
			}
		})
	}
}

func TestCumulativeCount_Combine(t *testing.T) {
	count := func(n uint64) *CumulativeCount {
		return CumulativeCount_builder{Count: n}.Build()
	}

	cases := []struct {
		Name        string
		X, Other    *CumulativeCount
		WantCombine *CumulativeCount
	}{
		{"both present", count(2), count(3), count(5)},
		{"nil receiver", nil, count(3), count(3)},
		{"nil argument", count(2), nil, count(2)},
		{"both nil", nil, nil, count(0)},
	}

	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			x := proto.Clone(tc.X).(*CumulativeCount)
			other := proto.Clone(tc.Other).(*CumulativeCount)

			got := x.Combine(other)

			if !proto.Equal(got, tc.WantCombine) {
				t.Fatalf("unexpected result: got %v, want %v", got, tc.WantCombine)
			}
			if !proto.Equal(x, tc.X) || !proto.Equal(other, tc.Other) {
				t.Fatalf("inputs changed: got %v and %v", x, other)
			}
		})
	}
}

func TestWatermark_Combine(t *testing.T) {
	watermark := func(n uint64) *Watermark {
		return Watermark_builder{Level: n}.Build()
	}

	cases := []struct {
		Name        string
		X, Other    *Watermark
		WantCombine *Watermark
	}{
		{"receiver is greater", watermark(3), watermark(2), watermark(3)},
		{"argument is greater", watermark(2), watermark(3), watermark(3)},
		{"nil receiver", nil, watermark(3), watermark(3)},
		{"nil argument", watermark(2), nil, watermark(2)},
		{"both nil", nil, nil, watermark(0)},
	}

	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			x := proto.Clone(tc.X).(*Watermark)
			other := proto.Clone(tc.Other).(*Watermark)

			got := x.Combine(other)

			if !proto.Equal(got, tc.WantCombine) {
				t.Fatalf("unexpected result: got %v, want %v", got, tc.WantCombine)
			}
			if !proto.Equal(x, tc.X) || !proto.Equal(other, tc.Other) {
				t.Fatalf("inputs changed: got %v and %v", x, other)
			}
		})
	}
}
