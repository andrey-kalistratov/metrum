## Git

- Use Conventional Commits.
- Create logical, atomic commits.
- Commit only when explicitly requested.
- Do not push, merge or rewrite history without approval.

## Development Workflow

Follow test-driven development (Red-Green-Refactor) for behavioral changes.

For each logical implementation unit:

1. Establish minimal types and interfaces with stubs where necessary.
2. Write tests and derive expected results from the approved specifications, independently of the implementation.
3. Verify that the tests fail for the expected reason.
4. Implement the specified behavior and verify that the tests pass.
5. Refactor as needed while preserving behavior.

Do not weaken assertions or change expected results merely to accommodate the implementation. Resolve discrepancies between specifications, tests, and implementation explicitly.

Run all relevant tests and validation checks before completing a change.

