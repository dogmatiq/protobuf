package metricsgrpc_test

import (
	"testing"

	. "github.com/dogmatiq/protobuf/metricsgrpc"
	"github.com/dogmatiq/protobuf/uuidpb"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoregistry"
)

func TestMetric(t *testing.T) {
	id := uuidpb.Generate

	eventStream := EventStreamSubject_builder{EventStreamId: id()}.Build()
	handler := HandlerSubject_builder{HandlerKey: id()}.Build()
	handlerEventStream := HandlerEventStreamSubject_builder{HandlerKey: id(), EventStreamId: id()}.Build()
	handlerMessageType := HandlerMessageTypeSubject_builder{HandlerKey: id(), MessageTypeId: id()}.Build()
	handlerQueue := HandlerQueueSubject_builder{HandlerKey: id(), QueueId: id()}.Build()
	queue := QueueSubject_builder{QueueId: id()}.Build()
	queueMessageType := QueueMessageTypeSubject_builder{QueueId: id(), MessageTypeId: id()}.Build()

	eventStreamSubject := Subject_builder{EventStream: eventStream}.Build()
	handlerSubject := Subject_builder{Handler: handler}.Build()
	handlerEventStreamSubject := Subject_builder{HandlerEventStream: handlerEventStream}.Build()
	handlerMessageTypeSubject := Subject_builder{HandlerMessageType: handlerMessageType}.Build()
	handlerQueueSubject := Subject_builder{HandlerQueue: handlerQueue}.Build()
	queueSubject := Subject_builder{Queue: queue}.Build()
	queueMessageTypeSubject := Subject_builder{QueueMessageType: queueMessageType}.Build()

	cases := []struct {
		Name    string
		Metric  Metric
		Subject *Subject
	}{
		{
			"AggregateInstanceEventStreamBindings",
			AggregateInstanceEventStreamBindings_builder{Subject: handlerEventStream}.Build(),
			handlerEventStreamSubject,
		},
		{
			"EventStreamLength",
			EventStreamLength_builder{Subject: eventStream}.Build(),
			eventStreamSubject,
		},
		{
			"HandlerCommandsFailing",
			HandlerCommandsFailing_builder{Subject: handlerMessageType}.Build(),
			handlerMessageTypeSubject,
		},
		{
			"HandlerCommandsHandled",
			HandlerCommandsHandled_builder{Subject: handlerMessageType}.Build(),
			handlerMessageTypeSubject,
		},
		{
			"HandlerCommandsReady",
			HandlerCommandsReady_builder{Subject: handlerMessageType}.Build(),
			handlerMessageTypeSubject,
		},
		{
			"HandlerDeadlinesCanceled",
			HandlerDeadlinesCanceled_builder{Subject: handlerMessageType}.Build(),
			handlerMessageTypeSubject,
		},
		{
			"HandlerDeadlinesFailing",
			HandlerDeadlinesFailing_builder{Subject: handlerMessageType}.Build(),
			handlerMessageTypeSubject,
		},
		{
			"HandlerDeadlinesHandled",
			HandlerDeadlinesHandled_builder{Subject: handlerMessageType}.Build(),
			handlerMessageTypeSubject,
		},
		{
			"HandlerDeadlinesReady",
			HandlerDeadlinesReady_builder{Subject: handlerMessageType}.Build(),
			handlerMessageTypeSubject,
		},
		{
			"HandlerDeadlinesScheduled",
			HandlerDeadlinesScheduled_builder{Subject: handlerMessageType}.Build(),
			handlerMessageTypeSubject,
		},
		{
			"HandlerEventStreamLag",
			HandlerEventStreamLag_builder{Subject: handlerEventStream}.Build(),
			handlerEventStreamSubject,
		},
		{
			"HandlerEventStreamStaleness",
			HandlerEventStreamStaleness_builder{Subject: handlerEventStream}.Build(),
			handlerEventStreamSubject,
		},
		{
			"HandlerEventsFailing",
			HandlerEventsFailing_builder{Subject: handlerMessageType}.Build(),
			handlerMessageTypeSubject,
		},
		{
			"HandlerEventsHandled",
			HandlerEventsHandled_builder{Subject: handlerMessageType}.Build(),
			handlerMessageTypeSubject,
		},
		{
			"HandlerEventsRecorded",
			HandlerEventsRecorded_builder{Subject: handlerMessageType}.Build(),
			handlerMessageTypeSubject,
		},
		{
			"ProcessInstanceQueueBindings",
			ProcessInstanceQueueBindings_builder{Subject: handlerQueue}.Build(),
			handlerQueueSubject,
		},
		{
			"ProcessInstancesEnded",
			ProcessInstancesEnded_builder{Subject: handler}.Build(),
			handlerSubject,
		},
		{
			"QueueCommandsFailing",
			QueueCommandsFailing_builder{Subject: queue}.Build(),
			queueSubject,
		},
		{
			"QueueCommandsOrphaned",
			QueueCommandsOrphaned_builder{Subject: queueMessageType}.Build(),
			queueMessageTypeSubject,
		},
		{
			"QueueCommandsReady",
			QueueCommandsReady_builder{Subject: queue}.Build(),
			queueSubject,
		},
		{
			"QueueCommandsRemoved",
			QueueCommandsRemoved_builder{Subject: queue}.Build(),
			queueSubject,
		},
		{
			"QueueDeadlinesFailing",
			QueueDeadlinesFailing_builder{Subject: queue}.Build(),
			queueSubject,
		},
		{
			"QueueDeadlinesOrphaned",
			QueueDeadlinesOrphaned_builder{Subject: queueMessageType}.Build(),
			queueMessageTypeSubject,
		},
		{
			"QueueDeadlinesReady",
			QueueDeadlinesReady_builder{Subject: queue}.Build(),
			queueSubject,
		},
		{
			"QueueDeadlinesRemoved",
			QueueDeadlinesRemoved_builder{Subject: queue}.Build(),
			queueSubject,
		},
		{
			"QueueDeadlinesScheduled",
			QueueDeadlinesScheduled_builder{Subject: queue}.Build(),
			queueSubject,
		},
	}

	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			t.Run("it returns its subject", func(t *testing.T) {
				got := tc.Metric.Subject()
				if !proto.Equal(got, tc.Subject) {
					t.Fatalf("unexpected subject: got %v, want %v", got, tc.Subject)
				}
			})

			t.Run("it has a tombstone state after being marked as one", func(t *testing.T) {
				tc.Metric.MarkAsTombstone()

				if !tc.Metric.HasTombstone() {
					t.Fatal("expected a tombstone state")
				}
			})
		})
	}

	t.Run("when the subject is absent", func(t *testing.T) {
		t.Run("it returns an empty subject", func(t *testing.T) {
			got := (&QueueCommandsReady{}).Subject()
			if got.HasKind() {
				t.Fatalf("unexpected subject: %v", got)
			}
		})
	})
}

func TestWatchMetricsResponse_Sample_MetricInterface(t *testing.T) {
	t.Run("when a metric is set", func(t *testing.T) {
		t.Run("it returns the metric", func(t *testing.T) {
			want := &QueueCommandsReady{}
			sample := WatchMetricsResponse_Sample_builder{QueueCommandsReady: want}.Build()

			got := sample.MetricInterface()
			if got != want {
				t.Fatalf("unexpected metric: got %v, want %v", got, want)
			}
		})
	})

	t.Run("when a metric is not set", func(t *testing.T) {
		t.Run("it returns nil", func(t *testing.T) {
			got := (&WatchMetricsResponse_Sample{}).MetricInterface()
			if got != nil {
				t.Fatalf("unexpected metric: %v", got)
			}
		})
	})
}

func TestWatchMetricsResponse_Sample_SetMetricInterface(t *testing.T) {
	t.Run("it sets each type of metric", func(t *testing.T) {
		fields := (&WatchMetricsResponse_Sample{}).
			ProtoReflect().
			Descriptor().
			Oneofs().
			ByName("metric").
			Fields()

		for i := range fields.Len() {
			field := fields.Get(i)

			t.Run(string(field.Message().Name()), func(t *testing.T) {
				mt, err := protoregistry.GlobalTypes.FindMessageByName(field.Message().FullName())
				if err != nil {
					t.Fatal(err)
				}

				want := mt.New().Interface().(Metric)

				sample := &WatchMetricsResponse_Sample{}
				sample.SetMetricInterface(want)

				if got := sample.MetricInterface(); got != want {
					t.Fatalf("unexpected metric: got %v, want %v", got, want)
				}
			})
		}
	})

	t.Run("it replaces the metric that the sample holds", func(t *testing.T) {
		sample := WatchMetricsResponse_Sample_builder{
			QueueCommandsReady: &QueueCommandsReady{},
		}.Build()

		want := &QueueDeadlinesReady{}
		sample.SetMetricInterface(want)

		if got := sample.MetricInterface(); got != want {
			t.Fatalf("unexpected metric: got %v, want %v", got, want)
		}
	})
}
