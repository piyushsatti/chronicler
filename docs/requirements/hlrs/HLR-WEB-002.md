# HLR-WEB-002: Connection setup and round trips are costed separately

**Kind:** constraint
**System:** [web](/docs/systems/web/README.md)

## Requirement

TCP connection setup and request round trips are separate costs.

## Conditions and scope

Vercel and the selected backend path determine connection behavior. Measure real page loads before setting a request or connection budget. The current routing plan does not establish latency or multiplexing behavior.

## Assessed by

Not yet decided.

## Basis

- Not yet decided: no need or other basis is recorded.
