import { create } from "@bufbuild/protobuf";
import type { WatchMetricsResponse_Sample } from "./metrics_pb.js";
import { type Subject, SubjectSchema } from "./subject_pb.js";

/**
 * Returns a `Subject` that holds the metric's subject message, such as its
 * `QueueSubject`. The result has the same type for every metric.
 *
 * If the metric's subject is absent, the returned `Subject` is empty.
 */
export function subjectOf(
  metric: NonNullable<WatchMetricsResponse_Sample["metric"]["value"]>,
): Subject {
  const subject = metric.subject;
  switch (subject?.$typeName) {
    case "dogma.metrics.v1alpha1.EventStreamSubject":
      return create(SubjectSchema, {
        kind: { case: "eventStream", value: subject },
      });
    case "dogma.metrics.v1alpha1.HandlerSubject":
      return create(SubjectSchema, {
        kind: { case: "handler", value: subject },
      });
    case "dogma.metrics.v1alpha1.HandlerEventStreamSubject":
      return create(SubjectSchema, {
        kind: { case: "handlerEventStream", value: subject },
      });
    case "dogma.metrics.v1alpha1.HandlerMessageTypeSubject":
      return create(SubjectSchema, {
        kind: { case: "handlerMessageType", value: subject },
      });
    case "dogma.metrics.v1alpha1.HandlerQueueSubject":
      return create(SubjectSchema, {
        kind: { case: "handlerQueue", value: subject },
      });
    case "dogma.metrics.v1alpha1.QueueSubject":
      return create(SubjectSchema, {
        kind: { case: "queue", value: subject },
      });
    case "dogma.metrics.v1alpha1.QueueMessageTypeSubject":
      return create(SubjectSchema, {
        kind: { case: "queueMessageType", value: subject },
      });
    case undefined:
      return create(SubjectSchema);
  }
}
