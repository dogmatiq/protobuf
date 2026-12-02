package metricsgrpc

// Subject returns a [Subject] that holds the [EventStreamSubject] of x.
func (x *EventStreamLength) Subject() *Subject {
	return NewSubjectBuilder().
		WithEventStream(x.GetSubject()).
		Build()
}

// MarkAsTombstone replaces the state of x with a tombstone.
func (x *EventStreamLength) MarkAsTombstone() {
	x.SetTombstone(&Tombstone{})
}

// setInSample sets the metric of s to x.
func (x *EventStreamLength) setInSample(s *WatchMetricsResponse_Sample) {
	s.SetEventStreamLength(x)
}

// Subject returns a [Subject] that holds the [HandlerEventStreamSubject] of x.
func (x *AggregateInstanceEventStreamBindings) Subject() *Subject {
	return NewSubjectBuilder().
		WithHandlerEventStream(x.GetSubject()).
		Build()
}

// MarkAsTombstone replaces the state of x with a tombstone.
func (x *AggregateInstanceEventStreamBindings) MarkAsTombstone() {
	x.SetTombstone(&Tombstone{})
}

// setInSample sets the metric of s to x.
func (x *AggregateInstanceEventStreamBindings) setInSample(s *WatchMetricsResponse_Sample) {
	s.SetAggregateInstanceEventStreamBindings(x)
}

// Subject returns a [Subject] that holds the [HandlerEventStreamSubject] of x.
func (x *HandlerEventStreamLag) Subject() *Subject {
	return NewSubjectBuilder().
		WithHandlerEventStream(x.GetSubject()).
		Build()
}

// MarkAsTombstone replaces the state of x with a tombstone.
func (x *HandlerEventStreamLag) MarkAsTombstone() {
	x.SetTombstone(&Tombstone{})
}

// setInSample sets the metric of s to x.
func (x *HandlerEventStreamLag) setInSample(s *WatchMetricsResponse_Sample) {
	s.SetHandlerEventStreamLag(x)
}

// Subject returns a [Subject] that holds the [HandlerEventStreamSubject] of x.
func (x *HandlerEventStreamStaleness) Subject() *Subject {
	return NewSubjectBuilder().
		WithHandlerEventStream(x.GetSubject()).
		Build()
}

// MarkAsTombstone replaces the state of x with a tombstone.
func (x *HandlerEventStreamStaleness) MarkAsTombstone() {
	x.SetTombstone(&Tombstone{})
}

// setInSample sets the metric of s to x.
func (x *HandlerEventStreamStaleness) setInSample(s *WatchMetricsResponse_Sample) {
	s.SetHandlerEventStreamStaleness(x)
}
