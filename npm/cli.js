#!/usr/bin/env node
'use strict';

const { spawn } = require('node:child_process');
const fs = require('node:fs');
const path = require('node:path');

const binaryName = process.platform === 'win32' ? 'bricks-ds.exe' : 'bricks-ds';
const binaryPath = path.join(__dirname, 'bin', binaryName);

if (!fs.existsSync(binaryPath)) {
  console.error(
    `bricks-ds binary not found at ${binaryPath}. Try reinstalling the package (npm rebuild @riggd/bricks-ds).`
  );
  process.exit(1);
}

const child = spawn(binaryPath, process.argv.slice(2), {
  stdio: 'inherit',
});

const forwardSignal = (signal) => {
  if (!child.killed) {
    try {
      child.kill(signal);
    } catch {
      // Child may have already exited.
    }
  }
};

process.on('SIGINT', () => forwardSignal('SIGINT'));
process.on('SIGTERM', () => forwardSignal('SIGTERM'));

child.on('error', (err) => {
  console.error(`Failed to launch bricks-ds: ${err.message}`);
  process.exit(1);
});

child.on('exit', (code, signal) => {
  if (signal === 'SIGINT') {
    process.exit(130);
  }
  if (signal) {
    process.exit(1);
  }
  process.exit(code ?? 1);
});
