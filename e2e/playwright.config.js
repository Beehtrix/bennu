// Code generated from BOOK.org by make tangle. DO NOT EDIT.

const { defineConfig } = require('@playwright/test');

module.exports = defineConfig({
  testDir: './tests',
  use: { baseURL: 'http://127.0.0.1:4004' },
  webServer: [
    {
      command: 'go run ./support',
      port: 4004,
      reuseExistingServer: false,
    },
    {
      command: 'go run .',
      cwd: '../examples/thermostat',
      port: 4000,
      reuseExistingServer: false,
    },
  ],
});
