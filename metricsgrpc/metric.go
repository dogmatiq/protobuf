package metricsgrpc

import (
	"fmt"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// Metric is the message of one metric, which holds a subject and a state.
type Metric interface {
	proto.Message

	// Subject returns a [Subject] that holds the metric's subject message, such
	// as its [QueueSubject]. The result has the same type for every metric.
	//
	// If the metric's subject is absent, the returned [Subject] is empty.
	Subject() *Subject

	// HasTombstone returns true if the metric's state is a tombstone.
	HasTombstone() bool

	// MarkAsTombstone replaces the metric's state, including any value, with a
	// tombstone.
	MarkAsTombstone()
}

// MetricInterface returns whichever metric the sample holds, as a [Metric].
//
// It returns nil if the sample's metric is not set, such as when the sample is
// for a metric that this package does not know.
func (x *WatchMetricsResponse_Sample) MetricInterface() Metric {
	return Map_WatchMetricsResponse_Sample_Metric[Metric](
		x,
		asMetric, // AggregateInstanceEventStreamBindings
		asMetric, // EventStreamLength
		asMetric, // HandlerCommandsFailing
		asMetric, // HandlerCommandsHandled
		asMetric, // HandlerCommandsReady
		asMetric, // HandlerDeadlinesCanceled
		asMetric, // HandlerDeadlinesFailing
		asMetric, // HandlerDeadlinesHandled
		asMetric, // HandlerDeadlinesReady
		asMetric, // HandlerDeadlinesScheduled
		asMetric, // HandlerEventStreamLag
		asMetric, // HandlerEventStreamStaleness
		asMetric, // HandlerEventsFailing
		asMetric, // HandlerEventsHandled
		asMetric, // HandlerEventsRecorded
		asMetric, // ProcessInstanceQueueBindings
		asMetric, // ProcessInstancesEnded
		asMetric, // QueueCommandsFailing
		asMetric, // QueueCommandsOrphaned
		asMetric, // QueueCommandsReady
		asMetric, // QueueCommandsRemoved
		asMetric, // QueueDeadlinesFailing
		asMetric, // QueueDeadlinesOrphaned
		asMetric, // QueueDeadlinesReady
		asMetric, // QueueDeadlinesRemoved
		asMetric, // QueueDeadlinesScheduled
		func() Metric { return nil },
	)
}

// SetMetricInterface sets the sample's metric to m, replacing any metric that it
// holds.
//
// It panics if m is not one of the metrics in this package.
func (x *WatchMetricsResponse_Sample) SetMetricInterface(m Metric) {
	metric := m.ProtoReflect()
	sample := x.ProtoReflect()
	fields := sample.Descriptor().Oneofs().ByName("metric").Fields()

	// The sample has one field for each type of metric. Set the field whose
	// message type is m's type.
	for i := range fields.Len() {
		field := fields.Get(i)

		if field.Message().FullName() == metric.Descriptor().FullName() {
			sample.Set(field, protoreflect.ValueOfMessage(metric))
			return
		}
	}

	panic(fmt.Sprintf("%s is not a metric", metric.Descriptor().FullName()))
}

// asMetric returns m as a [Metric].
func asMetric[M Metric](m M) Metric {
	return m
}
