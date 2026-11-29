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
