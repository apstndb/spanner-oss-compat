# Working on spanner-oss-compat

Read README.md, DESIGN.md and TODO.md. Keep cases synthetic and reproducible from this checkout. Never add cloud credentials, private captures, host paths or generated packages. Edit fixtures or adapters, then regenerate.

Run `make tools` followed by `make l0`, `make l1` and `make l2` from the root. After changing runtime checks, run `make l3` and `python3 scripts/runtime_report.py` after L2 to compare the three fresh reports. L2 and L3 require Docker and an unset `SPANNER_EMULATOR_HOST`. Keep the historical module independent with `GOWORK=off`. Run gofmt on edited Go files. Check both modules after changing dependencies.

Treat each fixed or newly failing case as a reviewable change. Include the input, tool revision, stage, native control where available and actual result. Keep upstream constraints and workarounds in DESIGN.md with a pointer from the relevant code. Never infer managed Spanner behavior from Emulator or Omni results.
