package metricsgrpc

// Combine returns the sum of the counts of x and other, such as the counts that
// two nodes report for one subject.
//
// It returns a new message, and leaves x and other unchanged. It treats a nil x
// or other as zero, so a metric whose state is a tombstone adds nothing to the
// sum.
func (x *CurrentCount) Combine(other *CurrentCount) *CurrentCount {
	return NewCurrentCountBuilder().
		WithCount(x.GetCount() + other.GetCount()).
		Build()
}

// Combine returns the sum of the counts of x and other, such as the counts that
// two nodes report for one subject.
//
// It returns a new message, and leaves x and other unchanged. It treats a nil x
// or other as zero, so a metric whose state is a tombstone adds nothing to the
// sum.
func (x *CumulativeCount) Combine(other *CumulativeCount) *CumulativeCount {
	return NewCumulativeCountBuilder().
		WithCount(x.GetCount() + other.GetCount()).
		Build()
}

// Combine returns the greater of the levels of x and other, such as the levels
// that two nodes report for one subject.
//
// It returns a new message, and leaves x and other unchanged. It treats a nil x
// or other as zero.
func (x *Watermark) Combine(other *Watermark) *Watermark {
	return NewWatermarkBuilder().
		WithLevel(max(x.GetLevel(), other.GetLevel())).
		Build()
}
