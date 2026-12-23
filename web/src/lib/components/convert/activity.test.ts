import { describe, expect, it } from "vitest";
import type { ConvertJob } from "../../api/client";
import { failedParts } from "./activity";

const job = { state: "failed", error: "no video stream" } as ConvertJob;

describe("failedParts", () => {
  it("names the worker before the error", () => {
    expect(failedParts({ ...job, node: "wkr02" })).toEqual(["wkr02", "no video stream"]);
  });
  it("names the worker once when the error starts with it", () => {
    expect(failedParts({ ...job, node: "wkr02", error: "worker wkr02: no video stream" })).toEqual(["wkr02", "no video stream"]);
  });
  it("shows only the error when no worker is known", () => {
    expect(failedParts(job)).toEqual(["no video stream"]);
  });
});
