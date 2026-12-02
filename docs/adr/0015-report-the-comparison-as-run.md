# 15. Report the comparison as it ran

Date: 2026-12-02
Status: Accepted

Supersedes the part of [ADR 0012](0012-comparison-method.md), kept by [ADR 0014](0014-lighter-comparison.md), that restarts the whole matrix after a fault in bid-storm, for this one matrix only. Everything else stands.

## Context
The twelve runs of the [run sheet](../comparison/run-sheet.md) were made on 2026-12-02. Seven made a recording. Five waited ten minutes for the load average to fall below 1.0, never saw it do so, and counted as harness failures. The runner's repeat step, which should have run each of those once more at the end of its round, never ran: its loop used a bash expansion that does nothing in the bash 3.2 that macOS ships. One recording, run 8, is unusable because the generator fell 61 ms behind. Judging the recordings also found that a check, `nothing_lost`, counted the proxy's refused calls as lost.

By ADR 0012 a fault in bid-storm sets every run aside and starts the matrix again with a new sheet.

## Options considered
1. Fix the repeat loop, issue a new sheet, run all twelve again.
2. Keep the recordings, say what is missing and why, and fix only the check (which reads recordings and changes none).

## Decision
Option 2, chosen by Dan. This comparison is not a benchmark that has to stand up: it is a record of two builds under one harness, with room for commentary on what happened and what didn't, and notes for a follow-up with better resources or another implementation.

- All seven recordings are published, the unusable one included and marked.
- The five empty slots and the missing repeats are reported as they are. No run is substituted and no slot is filled from another.
- The page makes no claim a group of one to three runs cannot support, and says where the method's own rule (a difference needs every run of one system on one side of the other's) is met only by a group of one.
- The `nothing_lost` fix is analysis only and applies to every recording the same way.

## Consequences
- The matrix is not what ADR 0012 and 0014 designed: Holdfast has one usable run in the limited condition and none in the open one. The write-up says that first.
- A stricter reading of ADR 0012 would restart. This ADR is the record that it was chosen not to.
- The runner still has the repeat bug. A later run of the missing slots starts from a fixed runner and a new sheet.
