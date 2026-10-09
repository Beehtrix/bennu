// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { defineConfig } = require('@playwright/test');

// examples names each example whose specs run with the suite, with its port.
const examples = [
  { name: 'thermostat', port: 4000 },
  { name: 'signup', port: 4002 },
];

const exampleProject = ({ name, port }) => ({
  name,
  testDir: `../examples/${name}/tests`,
  use: { baseURL: `http://127.0.0.1:${port}` },
});

const exampleServer = ({ name, port }) => ({
  command: 'go run .',
  cwd: `../examples/${name}`,
  port,
  reuseExistingServer: false,
});

module.exports = defineConfig({
  tsconfig: './jsconfig.json',
  projects: [
    {
      name: 'conformance',
      testDir: './tests',
      use: { baseURL: 'http://127.0.0.1:4004' },
    },
    ...examples.map(exampleProject),
  ],
  webServer: [
    {
      command: 'go run ./support',
      port: 4004,
      reuseExistingServer: false,
    },
    {
      command: 'go run ./support -addr 127.0.0.1:4005 -development',
      port: 4005,
      reuseExistingServer: false,
    },
    {
      command: 'sh support/restartable.sh',
      port: 4006,
      reuseExistingServer: false,
    },
    ...examples.map(exampleServer),
  ],
});
