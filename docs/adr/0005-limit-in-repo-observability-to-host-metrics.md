# ADR 0005: Limit in-repo observability to operator-started host metrics

- Status: Superseded by [ADR 0008](0008-retire-tether-and-harnessd.md)
- Date: 2026-10-19
- Implementation evidence (retired per ADR 0008): `10-layer-stack/`, `10-layer-stack/README.md`, `10-layer-stack/observability-stack/PORT-REGISTRY-PROPOSAL.md`

## Context

The repository previously carried a broader observability stack including a
duplicate Langfuse deployment and an OpenTelemetry Collector. That blurred the
boundary between NightForge and externally operated tracing infrastructure,
added secret and startup complexity, and implied a larger control plane than
the repository actually maintains.

NightForge needs host metrics it can inspect locally, but tracing/LLM
observability already has a canonical home outside this repository.

## Decision

Limit the in-repository observability stack to host metrics:

- Prometheus scrapes node-exporter;
- Grafana provides the dashboard;
- services bind loopback-only ports 31745, 31746, and 31750;
- the operator creates `.env` and starts the stack manually;
- the Grafana admin password is required at compose parse time rather than
  silently using a placeholder;
- Langfuse tracing is external to this repository at the operator's canonical
  endpoint.

Do not recreate the retired duplicate Langfuse or OTel Collector in this
repository without a new decision record.

## Consequences

Positive:

- smaller operational surface and clearer ownership;
- no hidden startup of observability services;
- secrets fail closed instead of using unsafe defaults;
- host metrics remain available without claiming LLM tracing is implemented
  here.

Negative / cost:

- trace/LLM troubleshooting requires access to infrastructure outside this
  repo;
- the historical `10-layer-stack` name can mislead readers;
- the operator must manage `.env` and service lifecycle manually.

## Evidence and notes

- Compose configuration lived in `10-layer-stack/observability-stack/`.
- Startup and port details lived in `10-layer-stack/README.md`.
- The retirement decision and port history were in
  `10-layer-stack/observability-stack/PORT-REGISTRY-PROPOSAL.md`.
- These paths were removed from NightForge per
  [ADR 0008](0008-retire-tether-and-harnessd.md).
- `harnessd` did not expose `/metrics`; scraping it was not part of that stack.
