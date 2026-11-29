import { create } from "@bufbuild/protobuf";
import { describe, expect, it } from "vitest";
import {
  combineCumulativeCounts,
  combineCurrentCounts,
  combineWatermarks,
} from "./value.js";
import {
  CumulativeCountSchema,
  CurrentCountSchema,
  WatermarkSchema,
} from "./value_pb.js";

describe("combineCurrentCounts", () => {
  const count = (n: bigint) => create(CurrentCountSchema, { count: n });

  it.each([
    ["both defined", count(2n), count(3n), count(5n)],
    ["first undefined", undefined, count(3n), count(3n)],
    ["second undefined", count(2n), undefined, count(2n)],
    ["both undefined", undefined, undefined, count(0n)],
  ])("%s", (_, a, b, want) => {
    expect(combineCurrentCounts(a, b)).toStrictEqual(want);
  });

  it("leaves its arguments unchanged", () => {
    const a = count(2n);
    const b = count(3n);
    combineCurrentCounts(a, b);
    expect([a, b]).toStrictEqual([count(2n), count(3n)]);
  });
});

describe("combineCumulativeCounts", () => {
  const count = (n: bigint) => create(CumulativeCountSchema, { count: n });

  it.each([
    ["both defined", count(2n), count(3n), count(5n)],
    ["first undefined", undefined, count(3n), count(3n)],
    ["second undefined", count(2n), undefined, count(2n)],
    ["both undefined", undefined, undefined, count(0n)],
  ])("%s", (_, a, b, want) => {
    expect(combineCumulativeCounts(a, b)).toStrictEqual(want);
  });

  it("leaves its arguments unchanged", () => {
    const a = count(2n);
    const b = count(3n);
    combineCumulativeCounts(a, b);
    expect([a, b]).toStrictEqual([count(2n), count(3n)]);
  });
});

describe("combineWatermarks", () => {
  const watermark = (n: bigint) => create(WatermarkSchema, { level: n });

  it.each([
    ["first is greater", watermark(3n), watermark(2n), watermark(3n)],
    ["second is greater", watermark(2n), watermark(3n), watermark(3n)],
    ["first undefined", undefined, watermark(3n), watermark(3n)],
    ["second undefined", watermark(2n), undefined, watermark(2n)],
    ["both undefined", undefined, undefined, watermark(0n)],
  ])("%s", (_, a, b, want) => {
    expect(combineWatermarks(a, b)).toStrictEqual(want);
  });

  it("leaves its arguments unchanged", () => {
    const a = watermark(2n);
    const b = watermark(3n);
    combineWatermarks(a, b);
    expect([a, b]).toStrictEqual([watermark(2n), watermark(3n)]);
  });
});
