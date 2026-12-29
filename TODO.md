# Follow-up work

1. Recheck the residual `UNNEST` and struct-array differences when `sqlc` publishes a relevant change, and record the first revision that fixes each observation.
2. Recheck the three overlapping `yo` projections on an upstream fix, and retain the historical control.
3. Recheck the pipe query and the historical session controls whenever the runtime pins change. Keep L3 manual and keep managed services out of pull request workflows.
4. Recheck the [managed sqlc snapshot](evidence/sqlc-20261229/README.md) whenever relevant tool, client, or runtime pins change, keeping each dated observation tied to the exact inputs from that run.
5. Recheck the parser recovery and sqlc nullable reader baselines on upstream changes. Keep syntax acceptance, error recovery, hint behavior, and successful row decoding separate.
