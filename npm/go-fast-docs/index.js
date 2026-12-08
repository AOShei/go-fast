'use strict';
// go-fast-docs: read documents of many formats into one model of text
// and tables, each block traced to its source, by running the gofast command
// installed with this package (one platform package carries it).

const { spawn } = require('node:child_process');
const fs = require('node:fs');
const path = require('node:path');
const readline = require('node:readline');

const PLATFORMS = {
  'linux-x64': '@go-fast-docs/linux-x64',
  'linux-arm64': '@go-fast-docs/linux-arm64',
  'darwin-x64': '@go-fast-docs/darwin-x64',
  'darwin-arm64': '@go-fast-docs/darwin-arm64',
  'win32-x64': '@go-fast-docs/win32-x64',
  'win32-arm64': '@go-fast-docs/win32-arm64',
};

/**
 * The path of the gofast command this package runs: the one the
 * environment variable GOFAST_BINARY names, or the one of this
 * platform's package.
 */
function binaryPath() {
  if (process.env.GOFAST_BINARY) return process.env.GOFAST_BINARY;
  const key = `${process.platform}-${process.arch}`;
  const pkg = PLATFORMS[key];
  if (!pkg) {
    throw new Error(`go-fast-docs has no gofast command for ${key}; set GOFAST_BINARY to one`);
  }
  let dir;
  try {
    dir = path.dirname(require.resolve(`${pkg}/package.json`));
  } catch {
    throw new Error(`the package ${pkg}, which holds the gofast command for ${key}, is not installed ` +
      '(installed without optional dependencies?); reinstall go-fast-docs, or set GOFAST_BINARY');
  }
  const bin = path.join(dir, 'bin', process.platform === 'win32' ? 'gofast.exe' : 'gofast');
  if (!fs.existsSync(bin)) throw new Error(`no gofast command at ${bin}`);
  return bin;
}

/** A document that could not be read; `kind` says why. */
class ExtractError extends Error {
  constructor(message, { path: p = null, kind = 'failed', stderr = '' } = {}) {
    super(p ? `${p}: ${message}` : message);
    this.name = 'ExtractError';
    this.path = p;
    this.kind = kind;
    this.detail = message;
    this.stderr = stderr;
  }
}

const KINDS = {
  password_required: 'PasswordRequiredError',
  wrong_password: 'WrongPasswordError',
  key_required: 'KeyRequiredError',
  limit_exceeded: 'LimitExceededError',
  unsupported: 'UnsupportedError',
  malformed: 'MalformedError',
  not_found: 'NotFoundError',
};
const errorClasses = {};
for (const [kind, name] of Object.entries(KINDS)) {
  errorClasses[name] = { [name]: class extends ExtractError {
    constructor(message, opts = {}) {
      super(message, { ...opts, kind });
      this.name = name;
    }
  } }[name];
}

function errorOf(p, err, stderr = '') {
  const kind = err.kind || 'failed';
  const C = KINDS[kind] ? errorClasses[KINDS[kind]] : ExtractError;
  return new C(err.message || '', { path: p, kind, stderr });
}

// The options, by name: the command's flag and what the value is.
const OPTIONS = {
  spans: ['spans', 'bool'],
  cells: ['cells', 'bool'],
  images: ['images', 'str'],
  children: ['children', 'boolOrStr'],
  furniture: ['furniture', 'bool'],
  stored: ['stored', 'boolOrList'],
  partMarkers: ['part-markers', 'bool'],
  locMarkers: ['loc-markers', 'bool'],
  excludeDisplay: ['exclude-display', 'boolOrList'],
  charset: ['charset', 'str'],
  keys: ['key', 'list'],
  xmlProfiles: ['xml-profile', 'list'],
  xmlAttributes: ['xml-attributes', 'bool'],
  maxInputBytes: ['max-input-bytes', 'int'],
  maxDecodedBytes: ['max-decoded-bytes', 'int'],
  maxTextBytes: ['max-text-bytes', 'int'],
  maxDepth: ['max-depth', 'int'],
  maxMemberBytes: ['max-member-bytes', 'int'],
  maxArchiveBytes: ['max-archive-bytes', 'int'],
  maxMemoryBytes: ['max-memory-bytes', 'int'],
};
const OWN = new Set(['format', 'password', 'timeout', 'workers', 'signal']);

// The environment variable the password is passed in: a command line can
// be read by every user of the machine, the environment only by its own.
const PASSWORD_ENV = 'GOFAST_NODE_PASSWORD';

function command(opts, workers) {
  const format = opts.format || 'json';
  if (!['json', 'markdown', 'text'].includes(format)) {
    throw new TypeError(`format ${JSON.stringify(format)}: json, markdown or text`);
  }
  const args = ['-envelope', '-quiet', '-format', format, '-j', String(workers)];
  for (const [name, value] of Object.entries(opts)) {
    if (OWN.has(name)) continue;
    if (!(name in OPTIONS)) {
      throw new TypeError(`unknown option ${JSON.stringify(name)}; the options are: ${[...Object.keys(OPTIONS), ...OWN].sort().join(', ')}`);
    }
    if (value === undefined || value === null) continue;
    const [flag, kind] = OPTIONS[name];
    if (typeof value === 'boolean') {
      if (!kind.startsWith('bool')) throw new TypeError(`${name}: not a yes-or-no option`);
      args.push(`-${flag}=${value}`);
    } else if (kind === 'list') {
      for (const v of Array.isArray(value) ? value : [value]) args.push(`-${flag}`, String(v));
    } else if (kind === 'boolOrList') {
      args.push(`-${flag}=${(Array.isArray(value) ? value : [value]).join(',')}`);
    } else if (kind === 'int') {
      if (!Number.isInteger(value)) throw new TypeError(`${name}: an integer`);
      args.push(`-${flag}=${value}`);
    } else {
      args.push(`-${flag}=${value}`);
    }
  }
  let env;
  if (opts.password !== undefined && opts.password !== null) {
    env = { ...process.env, [PASSWORD_ENV]: String(opts.password) };
    args.push('-password-env', PASSWORD_ENV);
  }
  return { format, args, env };
}

function decode(line, format, stderr = '') {
  const rec = JSON.parse(line);
  if (rec.error) return { path: rec.path, ok: false, error: errorOf(rec.path, rec.error, stderr) };
  if ('skipped' in rec) return { path: rec.path, ok: false, skipped: rec.skipped };
  return { path: rec.path, ok: true, document: rec[format === 'json' ? 'document' : format] };
}

function runOne(cmd, input, opts, what) {
  return new Promise((resolve, reject) => {
    const child = spawn(binaryPath(), cmd.args, {
      env: cmd.env, stdio: [input ? 'pipe' : 'ignore', 'pipe', 'pipe'],
      timeout: opts.timeout, signal: opts.signal, windowsHide: true,
    });
    const out = [];
    const err = [];
    child.stdout.on('data', (b) => out.push(b));
    child.stderr.on('data', (b) => err.push(b));
    child.on('error', reject);
    if (input) child.stdin.end(input);
    child.on('close', (code, signal) => {
      const stderr = Buffer.concat(err).toString('utf8');
      if (code !== 0 && code !== 1) {
        reject(new ExtractError(stderr.trim() || `gofast ended with ${signal || `status ${code}`}`, { stderr }));
        return;
      }
      const lines = Buffer.concat(out).toString('utf8').split('\n').filter((l) => l.trim());
      if (lines.length === 0) {
        reject(new ExtractError(stderr.trim() || 'gofast wrote nothing', { stderr }));
        return;
      }
      if (lines.length > 1) {
        reject(new RangeError(`${what} gives ${lines.length} documents (an archive, a directory, or children: 'separate'): use extractMany`));
        return;
      }
      const r = decode(lines[0], cmd.format, stderr);
      if (r.error) reject(r.error);
      else if ('skipped' in r) reject(new ExtractError(r.skipped, { path: r.path, kind: 'skipped', stderr }));
      else resolve(r.document);
    });
  });
}

/**
 * Read one document. Resolves to the document: an object for format
 * "json" (go-fast-core's model), a string for "markdown" and "text".
 * Rejects with an ExtractError (a subclass naming why) if it cannot be
 * read, and a RangeError for a path that gives several documents (a
 * directory, an archive): read those with extractMany.
 */
async function extract(file, opts = {}) {
  const cmd = command(opts, 1);
  cmd.args.push('--', String(file));
  return runOne(cmd, null, opts, JSON.stringify(String(file)));
}

/** Read one document from its bytes; its format is told from them. */
async function extractBytes(data, opts = {}) {
  const cmd = command(opts, 1);
  cmd.args.push('-');
  return runOne(cmd, Buffer.from(data), opts, 'the data');
}

/**
 * Read many files, directories and archives with one gofast command.
 * Yields a result for each document as it is read, in the order of the
 * paths given: { path, ok, document } or { path, ok: false, error } or
 * { path, ok: false, skipped }. Leaving the loop early stops the command.
 */
async function* extractMany(paths, opts = {}) {
  const names = [...paths].map(String);
  if (names.length === 0) return;
  const cmd = command(opts, opts.workers || require('node:os').availableParallelism());
  const child = spawn(binaryPath(), [...cmd.args, '--', ...names], {
    env: cmd.env, stdio: ['ignore', 'pipe', 'pipe'], signal: opts.signal, windowsHide: true,
  });
  // The command's messages are read as they come, so that it never waits
  // on them; the last of them are kept for an error.
  let tail = '';
  child.stderr.on('data', (b) => { tail = (tail + b.toString('utf8')).slice(-65536); });
  const closed = new Promise((resolve, reject) => {
    child.on('error', reject);
    child.on('close', (code, signal) => resolve({ code, signal }));
  });
  let finished = false;
  try {
    for await (const line of readline.createInterface({ input: child.stdout, crlfDelay: Infinity })) {
      if (line.trim()) yield decode(line, cmd.format);
    }
    const { code, signal } = await closed;
    finished = true;
    if (code !== 0 && code !== 1) {
      throw new ExtractError(tail.trim() || `gofast ended with ${signal || `status ${code}`}`, { stderr: tail });
    }
  } finally {
    if (!finished && child.exitCode === null) {
      child.kill();
      await closed.catch(() => {});
    }
  }
}

/** The version of the gofast command this package runs, as "v0.7.3". */
function version() {
  const out = require('node:child_process').execFileSync(binaryPath(), ['-version'], { encoding: 'utf8' });
  return out.trim().replace(/^gofast /, '');
}

const {
  NotFoundError,
  MalformedError,
  UnsupportedError,
  PasswordRequiredError,
  WrongPasswordError,
  KeyRequiredError,
  LimitExceededError,
} = errorClasses;

module.exports = {
  extract,
  extractBytes,
  extractMany,
  version,
  binaryPath,
  ExtractError,
  // Named one by one, so that ES modules see them (import { NotFoundError }).
  NotFoundError,
  MalformedError,
  UnsupportedError,
  PasswordRequiredError,
  WrongPasswordError,
  KeyRequiredError,
  LimitExceededError,
  // For the tests: the command line and environment for given options.
  _command: command, _PASSWORD_ENV: PASSWORD_ENV,
};
