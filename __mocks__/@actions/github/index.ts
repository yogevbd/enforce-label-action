// Minimal manual Jest mock for @actions/github
// The production code only imports types from @actions/github, but providing
// a basic runtime export avoids resolution errors in tests if code tries to
// require the package at runtime.
export const context = {} as any;
export default { context };

