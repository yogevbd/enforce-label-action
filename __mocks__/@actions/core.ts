import {jest} from "@jest/globals";
// Manual Jest mock for @actions/core
// Exports the functions used by the code/tests as jest.fn() so tests can
// spy on them and provide mock implementations via jest.
export const setFailed = jest.fn((message?: any) => {});
export const getInput = jest.fn((name: string, opts?: any) => '');
export const info = jest.fn((message?: any) => {});
export const debug = jest.fn((message?: any) => {});
export default { setFailed, getInput, info, debug };

