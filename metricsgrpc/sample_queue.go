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
