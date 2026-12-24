import type { RunSummary } from "./client";

/** Writes a cost as dollars and rupees, or only dollars when the run had no exchange rate. */
export function formatCost(run: Pick<RunSummary, "costUsd" | "usdInr">): string {
  const usd = `$${run.costUsd.toFixed(3)}`;
  return run.usdInr == null ? usd : `${usd}, ₹${(run.costUsd * run.usdInr).toFixed(2)}`;
}

/** Writes how many case runs passed, such as "3/4". */
export function formatPassed(run: Pick<RunSummary, "passedCount" | "caseRunCount">): string {
  return `${run.passedCount}/${run.caseRunCount}`;
}
