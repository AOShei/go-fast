#!/usr/bin/env node
'use strict';
// The gofast command, as installed with the package: runs it with the
// arguments given and passes its status on.
const { spawnSync } = require('node:child_process');
const { binaryPath } = require('../index.js');

const r = spawnSync(binaryPath(), process.argv.slice(2), { stdio: 'inherit', windowsHide: true });
if (r.error) {
  console.error(r.error.message);
  process.exit(1);
}
process.exit(r.status === null ? 1 : r.status);
