import { create } from "@bufbuild/protobuf";
import { describe, expect, it } from "vitest";
import {
  EventStreamLengthSchema,
  EventStreamSubjectSchema,
  HandlerCommandsReadySchema,
  HandlerEventStreamLagSchema,
  HandlerEventStreamSubjectSchema,
  HandlerMessageTypeSubjectSchema,
  HandlerQueueSubjectSchema,
  HandlerSubjectSchema,
  ProcessInstanceQueueBindingsSchema,
  ProcessInstancesEndedSchema,
  QueueCommandsOrphanedSchema,
  QueueCommandsReadySchema,
  QueueMessageTypeSubjectSchema,
  QueueSubjectSchema,
} from "./index.js";
import { subjectOf } from "./subject.js";

describe("subjectOf", () => {
  const eventStream = create(EventStreamSubjectSchema);
  const handler = create(HandlerSubjectSchema);
  const handlerEventStream = create(HandlerEventStreamSubjectSchema);
  const handlerMessageType = create(HandlerMessageTypeSubjectSchema);
  const handlerQueue = create(HandlerQueueSubjectSchema);
  const queue = create(QueueSubjectSchema);
  const queueMessageType = create(QueueMessageTypeSubjectSchema);

  it.each([
    [
      "eventStream",
      create(EventStreamLengthSchema, { subject: eventStream }),
      eventStream,
    ],
    [
      "handler",
      create(ProcessInstancesEndedSchema, { subject: handler }),
      handler,
    ],
    [
      "handlerEventStream",
      create(HandlerEventStreamLagSchema, { subject: handlerEventStream }),
      handlerEventStream,
    ],
    [
      "handlerMessageType",
      create(HandlerCommandsReadySchema, { subject: handlerMessageType }),
      handlerMessageType,
    ],
    [
      "handlerQueue",
      create(ProcessInstanceQueueBindingsSchema, { subject: handlerQueue }),
      handlerQueue,
    ],
    ["queue", create(QueueCommandsReadySchema, { subject: queue }), queue],
    [
      "queueMessageType",
      create(QueueCommandsOrphanedSchema, { subject: queueMessageType }),
      queueMessageType,
    ],
  ])("returns the %s subject of a metric", (want, metric, subject) => {
    const got = subjectOf(metric);
    expect(got.kind).toStrictEqual({ case: want, value: subject });
  });

  it("returns an empty subject if the metric's subject is absent", () => {
    const got = subjectOf(create(QueueCommandsReadySchema));
    expect(got.kind.case).toBeUndefined();
  });
});
