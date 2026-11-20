# Inline S3 Credentials Design

## Intent

Dynamic filesystem creation must read S3 credentials directly from YAML through `access_key` and `secret_key`.

The unified `filesystem` object uses `name` for existing mode and `name_prefix` for create mode; the two fields are mutually exclusive. The former `filesystem_lifecycle` key and scalar `filesystem` syntax are unsupported.

The control tool path has one source: `environment.dingo_binary`. The `filesystem` object does not accept a duplicate tool path.

## Constraints

- Remove support for `access_key_env` and `secret_key_env`; this is intentionally not backward compatible.
- Require non-empty `access_key` and `secret_key` in create mode.
- Keep the source YAML as the sole persisted plaintext credential input.
- Redact both credentials from JSON reports and effective configuration evidence.
- Continue suppressing raw command output and command errors that could contain credentials.

## Approach

Change `filesystem.S3` to hold inline credential fields and give it a custom JSON representation that emits `<redacted>` for both credential values. YAML decoding remains direct so the lifecycle command can consume the real values. Migrate examples, CI templates, documentation, tests, and the temporary cluster-40 validation YAML to the new schema.

