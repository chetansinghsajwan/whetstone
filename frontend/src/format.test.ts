import { describe, expect, it } from "vitest";
import { formatCost, formatPassed } from "./format";

describe("formatCost", () => {
  it("writes dollars and rupees when the run has a rate", () => {
    expect(formatCost({ costUsd: 0.5, usdInr: 90 })).toBe("$0.500, ₹45.00");
  });

  it("writes only dollars when the run has no rate", () => {
    expect(formatCost({ costUsd: 0.5, usdInr: null })).toBe("$0.500");
  });
});

describe("formatPassed", () => {
  it("writes passed over total", () => {
    expect(formatPassed({ passedCount: 3, caseRunCount: 4 })).toBe("3/4");
  });
});
