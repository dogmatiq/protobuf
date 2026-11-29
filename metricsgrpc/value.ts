import { create } from "@bufbuild/protobuf";
import {
  type CumulativeCount,
  CumulativeCountSchema,
  type CurrentCount,
  CurrentCountSchema,
  type Watermark,
  WatermarkSchema,
} from "./value_pb.js";

/**
 * Returns the sum of two current counts, such as the counts that two nodes
 * report for one subject.
 *
 * Returns a new message, and leaves a and b unchanged. Treats an undefined a or
 * b as zero, so a metric whose state is a tombstone adds nothing to the sum.
 */
export function combineCurrentCounts(
  a: CurrentCount | undefined,
  b: CurrentCount | undefined,
): CurrentCount {
  return create(CurrentCountSchema, {
    count: (a?.count ?? 0n) + (b?.count ?? 0n),
  });
}

/**
 * Returns the sum of two cumulative counts, such as the counts that two nodes
 * report for one subject.
 *
 * Returns a new message, and leaves a and b unchanged. Treats an undefined a or
 * b as zero, so a metric whose state is a tombstone adds nothing to the sum.
 */
export function combineCumulativeCounts(
  a: CumulativeCount | undefined,
  b: CumulativeCount | undefined,
): CumulativeCount {
  return create(CumulativeCountSchema, {
    count: (a?.count ?? 0n) + (b?.count ?? 0n),
  });
}

/**
 * Returns the greater of two watermarks, such as the watermarks that two nodes
 * report for one subject.
 *
 * Returns a new message, and leaves a and b unchanged. Treats an undefined a or
 * b as zero.
 */
export function combineWatermarks(
  a: Watermark | undefined,
  b: Watermark | undefined,
): Watermark {
  const x = a?.level ?? 0n;
  const y = b?.level ?? 0n;
  return create(WatermarkSchema, { level: x > y ? x : y });
}
