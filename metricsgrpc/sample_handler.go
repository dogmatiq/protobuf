package metricsgrpc

// Subject returns a [Subject] that holds the [HandlerMessageTypeSubject] of x.
func (x *HandlerCommandsReady) Subject() *Subject {
	return NewSubjectBuilder().
		WithHandlerMessageType(x.GetSubject()).
		Build()
}

// MarkAsTombstone replaces the state of x with a tombstone.
func (x *HandlerCommandsReady) MarkAsTombstone() {
	x.SetTombstone(&Tombstone{})
}

// setInSample sets the metric of s to x.
func (x *HandlerCommandsReady) setInSample(s *WatchMetricsResponse_Sample) {
	s.SetHandlerCommandsReady(x)
}

// Subject returns a [Subject] that holds the [HandlerMessageTypeSubject] of x.
func (x *HandlerCommandsFailing) Subject() *Subject {
	return NewSubjectBuilder().
		WithHandlerMessageType(x.GetSubject()).
		Build()
}

// MarkAsTombstone replaces the state of x with a tombstone.
func (x *HandlerCommandsFailing) MarkAsTombstone() {
	x.SetTombstone(&Tombstone{})
}

// setInSample sets the metric of s to x.
func (x *HandlerCommandsFailing) setInSample(s *WatchMetricsResponse_Sample) {
	s.SetHandlerCommandsFailing(x)
}

// Subject returns a [Subject] that holds the [HandlerMessageTypeSubject] of x.
func (x *HandlerCommandsHandled) Subject() *Subject {
	return NewSubjectBuilder().
		WithHandlerMessageType(x.GetSubject()).
		Build()
}

// MarkAsTombstone replaces the state of x with a tombstone.
func (x *HandlerCommandsHandled) MarkAsTombstone() {
	x.SetTombstone(&Tombstone{})
}

// setInSample sets the metric of s to x.
func (x *HandlerCommandsHandled) setInSample(s *WatchMetricsResponse_Sample) {
	s.SetHandlerCommandsHandled(x)
}

// Subject returns a [Subject] that holds the [HandlerMessageTypeSubject] of x.
func (x *HandlerDeadlinesScheduled) Subject() *Subject {
	return NewSubjectBuilder().
		WithHandlerMessageType(x.GetSubject()).
		Build()
}

// MarkAsTombstone replaces the state of x with a tombstone.
func (x *HandlerDeadlinesScheduled) MarkAsTombstone() {
	x.SetTombstone(&Tombstone{})
}

// setInSample sets the metric of s to x.
func (x *HandlerDeadlinesScheduled) setInSample(s *WatchMetricsResponse_Sample) {
	s.SetHandlerDeadlinesScheduled(x)
}

// Subject returns a [Subject] that holds the [HandlerMessageTypeSubject] of x.
func (x *HandlerDeadlinesReady) Subject() *Subject {
	return NewSubjectBuilder().
		WithHandlerMessageType(x.GetSubject()).
		Build()
}

// MarkAsTombstone replaces the state of x with a tombstone.
func (x *HandlerDeadlinesReady) MarkAsTombstone() {
	x.SetTombstone(&Tombstone{})
}

// setInSample sets the metric of s to x.
func (x *HandlerDeadlinesReady) setInSample(s *WatchMetricsResponse_Sample) {
	s.SetHandlerDeadlinesReady(x)
}

// Subject returns a [Subject] that holds the [HandlerMessageTypeSubject] of x.
func (x *HandlerDeadlinesFailing) Subject() *Subject {
	return NewSubjectBuilder().
		WithHandlerMessageType(x.GetSubject()).
		Build()
}

// MarkAsTombstone replaces the state of x with a tombstone.
func (x *HandlerDeadlinesFailing) MarkAsTombstone() {
	x.SetTombstone(&Tombstone{})
}

// setInSample sets the metric of s to x.
func (x *HandlerDeadlinesFailing) setInSample(s *WatchMetricsResponse_Sample) {
	s.SetHandlerDeadlinesFailing(x)
}

// Subject returns a [Subject] that holds the [HandlerMessageTypeSubject] of x.
func (x *HandlerDeadlinesHandled) Subject() *Subject {
	return NewSubjectBuilder().
		WithHandlerMessageType(x.GetSubject()).
		Build()
}

// MarkAsTombstone replaces the state of x with a tombstone.
func (x *HandlerDeadlinesHandled) MarkAsTombstone() {
	x.SetTombstone(&Tombstone{})
}

// setInSample sets the metric of s to x.
func (x *HandlerDeadlinesHandled) setInSample(s *WatchMetricsResponse_Sample) {
	s.SetHandlerDeadlinesHandled(x)
}

// Subject returns a [Subject] that holds the [HandlerMessageTypeSubject] of x.
func (x *HandlerDeadlinesCanceled) Subject() *Subject {
	return NewSubjectBuilder().
		WithHandlerMessageType(x.GetSubject()).
		Build()
}

// MarkAsTombstone replaces the state of x with a tombstone.
func (x *HandlerDeadlinesCanceled) MarkAsTombstone() {
	x.SetTombstone(&Tombstone{})
}

// setInSample sets the metric of s to x.
func (x *HandlerDeadlinesCanceled) setInSample(s *WatchMetricsResponse_Sample) {
	s.SetHandlerDeadlinesCanceled(x)
}

// Subject returns a [Subject] that holds the [HandlerMessageTypeSubject] of x.
func (x *HandlerEventsRecorded) Subject() *Subject {
	return NewSubjectBuilder().
		WithHandlerMessageType(x.GetSubject()).
		Build()
}

// MarkAsTombstone replaces the state of x with a tombstone.
func (x *HandlerEventsRecorded) MarkAsTombstone() {
	x.SetTombstone(&Tombstone{})
}

// setInSample sets the metric of s to x.
func (x *HandlerEventsRecorded) setInSample(s *WatchMetricsResponse_Sample) {
	s.SetHandlerEventsRecorded(x)
}

// Subject returns a [Subject] that holds the [HandlerMessageTypeSubject] of x.
func (x *HandlerEventsHandled) Subject() *Subject {
	return NewSubjectBuilder().
		WithHandlerMessageType(x.GetSubject()).
		Build()
}

// MarkAsTombstone replaces the state of x with a tombstone.
func (x *HandlerEventsHandled) MarkAsTombstone() {
	x.SetTombstone(&Tombstone{})
}

// setInSample sets the metric of s to x.
func (x *HandlerEventsHandled) setInSample(s *WatchMetricsResponse_Sample) {
	s.SetHandlerEventsHandled(x)
}

// Subject returns a [Subject] that holds the [HandlerMessageTypeSubject] of x.
func (x *HandlerEventsFailing) Subject() *Subject {
	return NewSubjectBuilder().
		WithHandlerMessageType(x.GetSubject()).
		Build()
}

// MarkAsTombstone replaces the state of x with a tombstone.
func (x *HandlerEventsFailing) MarkAsTombstone() {
	x.SetTombstone(&Tombstone{})
}

// setInSample sets the metric of s to x.
func (x *HandlerEventsFailing) setInSample(s *WatchMetricsResponse_Sample) {
	s.SetHandlerEventsFailing(x)
}

// Subject returns a [Subject] that holds the [HandlerSubject] of x.
func (x *ProcessInstancesEnded) Subject() *Subject {
	return NewSubjectBuilder().
		WithHandler(x.GetSubject()).
		Build()
}

// MarkAsTombstone replaces the state of x with a tombstone.
func (x *ProcessInstancesEnded) MarkAsTombstone() {
	x.SetTombstone(&Tombstone{})
}

// setInSample sets the metric of s to x.
func (x *ProcessInstancesEnded) setInSample(s *WatchMetricsResponse_Sample) {
	s.SetProcessInstancesEnded(x)
}
