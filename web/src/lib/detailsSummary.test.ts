import { describe, expect, it } from "vitest";
import { detailsSummary } from "./format";

const GB = 1024 ** 3;

describe("detailsSummary", () => {
  it("shows container and size for one file", () => {
    expect(detailsSummary({ container: "mkv", sizeBytes: 5 * GB })).toBe("Details · MKV · 5.0 GB");
  });

  it("shows the file count and total size for several files", () => {
    const versions = [
      { id: "a", name: "1080p h264", lead: true, sizeBytes: 5 * GB, streams: [] },
      { id: "b", name: "1080p hevc", lead: false, sizeBytes: 1.3 * GB, streams: [] },
    ];
    expect(detailsSummary({ container: "mkv", sizeBytes: 5 * GB, versions })).toBe("Details · 2 files · 6.3 GB");
  });
});
