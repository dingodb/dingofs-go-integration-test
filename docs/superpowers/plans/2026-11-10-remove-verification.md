# Remove redundant verification configuration

User-approved scope: remove YAML verification and minimum byte thresholds; preserve parameter validation, concrete mandatory assertions, actual VerifiedBytes statistics and historical report readability. Merge overall acceptance into description, step-local constraints into steps, and preserve design/limitations. No general YAML execution engine.

- [x] Migrate all case definitions and documentation, preserving acceptance semantics.
- [x] Convert parameter minimum functions into validators, retain backend/relationship limits.
- [x] Remove minimum gate from check.Spec/Ledger; retain missing/failed/error classifications.
- [x] Migrate parser, CLI and report snapshots; reject old YAML; read legacy reports.
- [x] Update assertion and statistics tests; full Go suite and generated catalog check; review.

Review: independent runtime review found no important issues; current architecture and report-example documentation updated to remove old minimum-gate claims. YAML migration preserved IDs, parameters, design, required checks and step ordering. Historical report fields are optional snapshot fields used only for reading/rendering old evidence.

Validation completed: `go test ./...` passed (cases 203.261s, executor 120.670s). Full log: /tmp/go-auto-remove-verification-full.log. CLI validated 53 definitions; generated catalog --check passed. Dedicated tests cover legacy-field rejection, historical report read/render without status changes, omitted assertions, corrupted/truncated/wrong-version reads, and actual-byte statistics. No live cluster tests performed.
