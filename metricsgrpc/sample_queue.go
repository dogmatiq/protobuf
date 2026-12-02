package metricsgrpc

// Subject returns a [Subject] that holds the [QueueSubject] of x.
func (x *QueueDeadlinesScheduled) Subject() *Subject {
	return NewSubjectBuilder().
		WithQueue(x.GetSubject()).
		Build()
}

// MarkAsTombstone replaces the state of x with a tombstone.
func (x *QueueDeadlinesScheduled) MarkAsTombstone() {
	x.SetTombstone(&Tombstone{})
}

// setInSample sets the metric of s to x.
func (x *QueueDeadlinesScheduled) setInSample(s *WatchMetricsResponse_Sample) {
	s.SetQueueDeadlinesScheduled(x)
}

// Subject returns a [Subject] that holds the [QueueSubject] of x.
func (x *QueueCommandsReady) Subject() *Subject {
	return NewSubjectBuilder().
		WithQueue(x.GetSubject()).
		Build()
}

// MarkAsTombstone replaces the state of x with a tombstone.
func (x *QueueCommandsReady) MarkAsTombstone() {
	x.SetTombstone(&Tombstone{})
}

// setInSample sets the metric of s to x.
func (x *QueueCommandsReady) setInSample(s *WatchMetricsResponse_Sample) {
	s.SetQueueCommandsReady(x)
}

// Subject returns a [Subject] that holds the [QueueSubject] of x.
func (x *QueueDeadlinesReady) Subject() *Subject {
	return NewSubjectBuilder().
		WithQueue(x.GetSubject()).
		Build()
}

// MarkAsTombstone replaces the state of x with a tombstone.
func (x *QueueDeadlinesReady) MarkAsTombstone() {
	x.SetTombstone(&Tombstone{})
}

// setInSample sets the metric of s to x.
func (x *QueueDeadlinesReady) setInSample(s *WatchMetricsResponse_Sample) {
	s.SetQueueDeadlinesReady(x)
}

// Subject returns a [Subject] that holds the [QueueSubject] of x.
func (x *QueueCommandsFailing) Subject() *Subject {
	return NewSubjectBuilder().
		WithQueue(x.GetSubject()).
		Build()
}

// MarkAsTombstone replaces the state of x with a tombstone.
func (x *QueueCommandsFailing) MarkAsTombstone() {
	x.SetTombstone(&Tombstone{})
}

// setInSample sets the metric of s to x.
func (x *QueueCommandsFailing) setInSample(s *WatchMetricsResponse_Sample) {
	s.SetQueueCommandsFailing(x)
}

// Subject returns a [Subject] that holds the [QueueSubject] of x.
func (x *QueueDeadlinesFailing) Subject() *Subject {
	return NewSubjectBuilder().
		WithQueue(x.GetSubject()).
		Build()
}

// MarkAsTombstone replaces the state of x with a tombstone.
func (x *QueueDeadlinesFailing) MarkAsTombstone() {
	x.SetTombstone(&Tombstone{})
}

// setInSample sets the metric of s to x.
func (x *QueueDeadlinesFailing) setInSample(s *WatchMetricsResponse_Sample) {
	s.SetQueueDeadlinesFailing(x)
}

// Subject returns a [Subject] that holds the [QueueMessageTypeSubject] of x.
func (x *QueueCommandsOrphaned) Subject() *Subject {
	return NewSubjectBuilder().
		WithQueueMessageType(x.GetSubject()).
		Build()
}

// MarkAsTombstone replaces the state of x with a tombstone.
func (x *QueueCommandsOrphaned) MarkAsTombstone() {
	x.SetTombstone(&Tombstone{})
}

// setInSample sets the metric of s to x.
func (x *QueueCommandsOrphaned) setInSample(s *WatchMetricsResponse_Sample) {
	s.SetQueueCommandsOrphaned(x)
}

// Subject returns a [Subject] that holds the [QueueMessageTypeSubject] of x.
func (x *QueueDeadlinesOrphaned) Subject() *Subject {
	return NewSubjectBuilder().
		WithQueueMessageType(x.GetSubject()).
		Build()
}

// MarkAsTombstone replaces the state of x with a tombstone.
func (x *QueueDeadlinesOrphaned) MarkAsTombstone() {
	x.SetTombstone(&Tombstone{})
}

// setInSample sets the metric of s to x.
func (x *QueueDeadlinesOrphaned) setInSample(s *WatchMetricsResponse_Sample) {
	s.SetQueueDeadlinesOrphaned(x)
}

// Subject returns a [Subject] that holds the [QueueSubject] of x.
func (x *QueueCommandsRemoved) Subject() *Subject {
	return NewSubjectBuilder().
		WithQueue(x.GetSubject()).
		Build()
}

// MarkAsTombstone replaces the state of x with a tombstone.
func (x *QueueCommandsRemoved) MarkAsTombstone() {
	x.SetTombstone(&Tombstone{})
}

// setInSample sets the metric of s to x.
func (x *QueueCommandsRemoved) setInSample(s *WatchMetricsResponse_Sample) {
	s.SetQueueCommandsRemoved(x)
}

// Subject returns a [Subject] that holds the [QueueSubject] of x.
func (x *QueueDeadlinesRemoved) Subject() *Subject {
	return NewSubjectBuilder().
		WithQueue(x.GetSubject()).
		Build()
}

// MarkAsTombstone replaces the state of x with a tombstone.
func (x *QueueDeadlinesRemoved) MarkAsTombstone() {
	x.SetTombstone(&Tombstone{})
}

// setInSample sets the metric of s to x.
func (x *QueueDeadlinesRemoved) setInSample(s *WatchMetricsResponse_Sample) {
	s.SetQueueDeadlinesRemoved(x)
}

// Subject returns a [Subject] that holds the [HandlerQueueSubject] of x.
func (x *ProcessInstanceQueueBindings) Subject() *Subject {
	return NewSubjectBuilder().
		WithHandlerQueue(x.GetSubject()).
		Build()
}

// MarkAsTombstone replaces the state of x with a tombstone.
func (x *ProcessInstanceQueueBindings) MarkAsTombstone() {
	x.SetTombstone(&Tombstone{})
}

// setInSample sets the metric of s to x.
func (x *ProcessInstanceQueueBindings) setInSample(s *WatchMetricsResponse_Sample) {
	s.SetProcessInstanceQueueBindings(x)
}
